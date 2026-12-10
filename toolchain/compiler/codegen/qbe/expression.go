package qbe

import (
	"blom/ast"
	"blom/tokens"
	"fmt"
	"math"

	"github.com/xhyrom/blom/qbe/ir"
)

var void = operand{value: ir.Int(0), typ: ast.Void}

// expr compiles an expression. hint is the type the surrounding code expects
// (or nil); untyped numeric literals take it.
func (c *Codegen) expr(node ast.Node, hint ast.Type) operand {
	switch node := node.(type) {
	case *ast.IntLiteral:
		return intLiteral(node, hint, false)
	case *ast.FloatLiteral:
		t := ast.Type(ast.Float64)
		if hint == ast.Float32 {
			t = ast.Float32
		}
		return operand{value: constant(node.Value, t), typ: t}
	case *ast.BooleanLiteral:
		value := int64(0)
		if node.Value {
			value = 1
		}
		return operand{value: ir.Int(value), typ: ast.Boolean}
	case *ast.CharLiteral:
		return operand{value: ir.Int(int64(byte(node.Value))), typ: ast.Char}
	case *ast.StringLiteral:
		if hint == ast.CString {
			return operand{value: c.cstrLiteral(node.Value), typ: ast.CString}
		}
		return operand{value: c.stringLiteral(node.Value), typ: ast.String}
	case *ast.InterpolatedString:
		return c.interpolate(node)
	case *ast.Index:
		address, t := c.indexAddress(node)
		return operand{value: c.load(t, address), typ: t}
	case *ast.Slice:
		return c.slice(node)
	case *ast.ArrayLiteral:
		return c.arrayLiteral(node, hint)
	case *ast.IdentifierLiteral:
		if node.Variant != nil {
			return c.variant(node.Variant, nil)
		}
		variable := c.lookup(node.Value, node)
		return operand{value: c.load(variable.typ, variable.slot), typ: variable.typ}
	case *ast.GroupedExpression:
		return c.expr(node.Expression, hint)
	case *ast.UnaryExpression:
		return c.unary(node, hint)
	case *ast.BinaryExpression:
		return c.binary(node, hint)
	case *ast.Assignment:
		return c.assignment(node)
	case *ast.Cast:
		// the value keeps its own type; the cast is what converts it
		return c.convert(c.expr(node.Value, nil), node.Type)
	case *ast.StructLiteral:
		return c.structLiteral(node)
	case *ast.Field:
		address, t := c.fieldAddress(node)
		return operand{value: c.load(t, address), typ: t}
	case *ast.MethodCall:
		if node.Builtin != "" {
			return c.builtinMethod(node)
		}
		if node.Dynamic != nil {
			return c.dynamicCall(node)
		}
		return c.call(node.Resolved)
	case *ast.SizeOf:
		return operand{value: ir.Int(int64(c.size(node.Type))), typ: ast.UnsignedInt64}
	case *ast.FunctionCall:
		if node.Variant != nil {
			return c.variant(node.Variant, node.Args)
		}
		return c.call(node)
	case *ast.Path:
		if node.Variant != nil {
			return c.variant(node.Variant, nil)
		}
	case *ast.Match:
		return c.match(node)
	case *ast.InfixCall:
		if node.FunctionCall != nil {
			return c.call(node.FunctionCall)
		}
	case *ast.Block:
		return c.blockExpression(node, hint)
	case *ast.If:
		return c.ifExpression(node, node.Type)
	case *ast.WhileLoop:
		c.statement(node)
		return void
	}

	panic(unsupported(fmt.Sprintf("expression %T", node), node))
}

func intLiteral(node *ast.IntLiteral, hint ast.Type, negate bool) operand {
	value := node.Value
	if negate {
		value = -value
	}
	magnitude := node.Magnitude
	if magnitude == 0 && value != 0 {
		magnitude = uint64(value)
	}

	switch {
	case hint != nil && isFloat(hint):
		number := float64(magnitude)
		if negate {
			number = -number
		}
		return operand{value: constant(number, hint), typ: hint}
	case hint != nil && isInteger(hint) && hint != ast.Boolean:
		return operand{value: ir.Int(wrap(value, hint)), typ: hint}
	case hint != nil && isAddress(hint):
		return operand{value: ir.Int(value), typ: ast.Int64}
	case magnitude > math.MaxInt64:
		return operand{value: ir.Int(int64(magnitude)), typ: ast.UnsignedInt64}
	case value < math.MinInt32 || value > math.MaxInt32:
		return operand{value: ir.Int(value), typ: ast.Int64}
	}

	return operand{value: ir.Int(value), typ: ast.Int32}
}

// wrap folds a constant into the range of the integer type t.
func wrap(value int64, t ast.Type) int64 {
	switch t {
	case ast.Int8:
		return int64(int8(value))
	case ast.UnsignedInt8, ast.Char:
		return int64(uint8(value))
	case ast.Int16:
		return int64(int16(value))
	case ast.UnsignedInt16:
		return int64(uint16(value))
	case ast.Int32:
		return int64(int32(value))
	case ast.UnsignedInt32:
		return int64(uint32(value))
	}

	return value
}

func (c *Codegen) lookup(name string, node ast.Node) *variable {
	variable, ok := c.scopes.GetValue(name)
	if !ok {
		panic(unsupported(fmt.Sprintf("unknown variable %q", name), node))
	}

	return variable
}

// lvalue returns the address of an assignable expression and its type.
func (c *Codegen) lvalue(node ast.Node) (ir.Value, ast.Type) {
	switch node := node.(type) {
	case *ast.IdentifierLiteral:
		variable := c.lookup(node.Value, node)
		return variable.slot, variable.typ
	case *ast.GroupedExpression:
		return c.lvalue(node.Expression)
	case *ast.Field:
		return c.fieldAddress(node)
	case *ast.Index:
		return c.indexAddress(node)
	case *ast.UnaryExpression:
		if node.Operator == tokens.Asterisk {
			pointer := c.expr(node.Operand, nil)
			return pointer.value, pointee(pointer.typ, node)
		}
	}

	panic(unsupported(fmt.Sprintf("assignment target %T", node), node))
}

func pointee(t ast.Type, node ast.Node) ast.Type {
	pointer, ok := t.(ast.PointerType)
	if !ok {
		panic(unsupported(fmt.Sprintf("dereference of %s", t), node))
	}

	return pointer.Inner
}

func (c *Codegen) unary(node *ast.UnaryExpression, hint ast.Type) operand {
	switch node.Operator {
	case tokens.Plus:
		return c.expr(node.Operand, hint)
	case tokens.Minus:
		// fold negative literals so -2147483648 is a valid i32
		if literal, ok := node.Operand.(*ast.IntLiteral); ok {
			return intLiteral(literal, hint, true)
		}
		if literal, ok := node.Operand.(*ast.FloatLiteral); ok {
			return c.expr(&ast.FloatLiteral{Value: -literal.Value, Loc: literal.Loc}, hint)
		}

		value := c.expr(node.Operand, hint)
		return c.normalize(operand{value: c.b.Convert(ir.Neg, class(value.typ), value.value), typ: value.typ})
	case tokens.Not:
		return operand{value: c.b.Compare(ir.Word, ir.Eq, c.condition(node.Operand), ir.Int(0)), typ: ast.Boolean}
	case tokens.Tilde:
		value := c.expr(node.Operand, hint)
		return c.normalize(operand{value: c.b.Binary(class(value.typ), ir.Xor, value.value, ir.Int(-1)), typ: value.typ})
	case tokens.Ampersand:
		address, t := c.lvalue(node.Operand)
		return operand{value: address, typ: ast.NewPointer(t)}
	case tokens.Asterisk:
		pointer := c.expr(node.Operand, nil)
		t := pointee(pointer.typ, node)
		return operand{value: c.load(t, pointer.value), typ: t}
	}

	panic(unsupported(fmt.Sprintf("unary operator %s", node.Operator), node))
}

func isUntyped(node ast.Node) bool {
	switch node := node.(type) {
	case *ast.IntLiteral, *ast.FloatLiteral:
		return true
	case *ast.GroupedExpression:
		return isUntyped(node.Expression)
	case *ast.UnaryExpression:
		return (node.Operator == tokens.Minus || node.Operator == tokens.Plus || node.Operator == tokens.Tilde) && isUntyped(node.Operand)
	case *ast.BinaryExpression:
		return isUntyped(node.Left) && isUntyped(node.Right)
	}

	return false
}

func isComparison(operator tokens.TokenKind) bool {
	switch operator {
	case tokens.Equals, tokens.NotEquals, tokens.LessThan, tokens.LessThanOrEqual, tokens.GreaterThan, tokens.GreaterThanOrEqual:
		return true
	}

	return false
}

func (c *Codegen) binary(node *ast.BinaryExpression, hint ast.Type) operand {
	if node.Resolved != nil {
		return c.expr(node.Resolved, hint)
	}

	operator := node.Operator

	if operator == tokens.And || operator == tokens.Or {
		return c.logical(node)
	}

	if isComparison(operator) {
		hint = nil
	}

	// an untyped literal takes the type of the other operand
	var left, right operand
	if isUntyped(node.Left) && !isUntyped(node.Right) {
		right = c.expr(node.Right, hint)
		left = c.expr(node.Left, right.typ)
	} else {
		left = c.expr(node.Left, hint)
		rightHint := hint
		if isUntyped(node.Right) {
			rightHint = left.typ
		}
		right = c.expr(node.Right, rightHint)
	}

	if left.typ == ast.String && right.typ == ast.String {
		switch operator {
		case tokens.Equals, tokens.NotEquals:
			equal := c.stringEqual(left.value, right.value)
			if operator == tokens.NotEquals {
				equal = c.b.Compare(ir.Word, ir.Eq, equal, ir.Int(0))
			}
			return operand{value: equal, typ: ast.Boolean}
		default:
			// order by the sign of the byte-wise comparison
			order := c.stringCompare(left.value, right.value)
			return operand{value: c.b.Compare(ir.Word, comparison(operator, ast.Int32), order, ir.Int(0)), typ: ast.Boolean}
		}
	}

	return c.arithmetic(operator, left, right, node)
}

// arithmetic applies a binary operator to two compiled operands.
func (c *Codegen) arithmetic(operator tokens.TokenKind, left operand, right operand, node ast.Node) operand {
	switch operator {
	case tokens.DoubleLessThan, tokens.DoubleGreaterThan:
		return c.shift(operator, left, right)
	case tokens.Plus, tokens.Minus:
		if pointer, ok := left.typ.(ast.PointerType); ok && isInteger(right.typ) {
			return c.pointerOffset(operator, left, right, pointer.Inner)
		}
	}

	t := common(left.typ, right.typ)
	left, right = c.convert(left, t), c.convert(right, t)

	if isComparison(operator) {
		return operand{
			value: c.b.Compare(class(t), comparison(operator, t), left.value, right.value),
			typ:   ast.Boolean,
		}
	}

	var op ir.BinOp
	switch operator {
	case tokens.Plus:
		op = ir.Add
	case tokens.Minus:
		op = ir.Sub
	case tokens.Asterisk:
		op = ir.Mul
	case tokens.Slash:
		op = ir.Div
		if isInteger(t) && !isSigned(t) {
			op = ir.UDiv
		}
	case tokens.PercentSign:
		op = ir.Rem
		if isInteger(t) && !isSigned(t) {
			op = ir.URem
		}
	case tokens.Ampersand:
		op = ir.And
	case tokens.VerticalLine:
		op = ir.Or
	case tokens.CircumflexAccent:
		op = ir.Xor
	default:
		panic(unsupported(fmt.Sprintf("binary operator %s", operator), node))
	}

	return c.normalize(operand{value: c.b.Binary(class(t), op, left.value, right.value), typ: t})
}

// logical compiles && and || with short-circuit evaluation.
func (c *Codegen) logical(node *ast.BinaryExpression) operand {
	rhs := c.b.Label("logic.rhs")
	end := c.b.Label("logic.end")

	left := c.condition(node.Left)
	from := c.b.Current().Label

	// && skips the right side when the left is false, || when it is true
	shortCircuit := ir.Int(0)
	if node.Operator == tokens.And {
		c.b.Jnz(left, rhs, end)
	} else {
		shortCircuit = ir.Int(1)
		c.b.Jnz(left, end, rhs)
	}

	c.b.StartBlock(rhs)
	right := c.condition(node.Right)
	rhsEnd := c.b.Current().Label
	c.b.Jmp(end)

	c.b.StartBlock(end)
	result := c.b.Phi(ir.Word, ir.PhiArg{Label: from, Value: shortCircuit}, ir.PhiArg{Label: rhsEnd, Value: right})

	return operand{value: result, typ: ast.Boolean}
}

// assignment compiles `target = value` and compound forms like `target += value`
// (the target's address is computed once).
func (c *Codegen) assignment(node *ast.Assignment) operand {
	address, t := c.lvalue(node.Left)

	var value operand
	if node.IsCompound() {
		current := operand{value: c.load(t, address), typ: t}
		rightHint := t
		if node.Operator == tokens.DoubleLessThan || node.Operator == tokens.DoubleGreaterThan {
			rightHint = nil
		}
		value = c.arithmetic(node.Operator, current, c.expr(node.Right, rightHint), node)
	} else {
		value = c.expr(node.Right, t)
	}

	value = c.convert(value, t)
	c.store(t, value.value, address)
	return value
}

func (c *Codegen) shift(operator tokens.TokenKind, value operand, amount operand) operand {
	// QBE takes the shift amount as a word
	amount = c.convert(amount, ast.Int32)

	op := ir.Shl
	if operator == tokens.DoubleGreaterThan {
		op = ir.Sar
		if !isSigned(value.typ) {
			op = ir.Shr
		}
	}

	return c.normalize(operand{value: c.b.Binary(class(value.typ), op, value.value, amount.value), typ: value.typ})
}

// pointerOffset computes pointer ± n elements.
func (c *Codegen) pointerOffset(operator tokens.TokenKind, pointer operand, n operand, element ast.Type) operand {
	offset := c.convert(n, ast.Int64).value
	if elementSize := int64(c.size(element)); elementSize != 1 {
		offset = c.b.Binary(ir.Long, ir.Mul, offset, ir.Int(elementSize))
	}

	op := ir.Add
	if operator == tokens.Minus {
		op = ir.Sub
	}

	return operand{value: c.b.Binary(ir.Long, op, pointer.value, offset), typ: pointer.typ}
}

func comparison(operator tokens.TokenKind, t ast.Type) ir.Cond {
	float := isFloat(t)
	signed := isSigned(t)

	switch operator {
	case tokens.Equals:
		return ir.Eq
	case tokens.NotEquals:
		return ir.Ne
	case tokens.LessThan:
		return pick(float, signed, ir.Lt, ir.Slt, ir.Ult)
	case tokens.LessThanOrEqual:
		return pick(float, signed, ir.Le, ir.Sle, ir.Ule)
	case tokens.GreaterThan:
		return pick(float, signed, ir.Gt, ir.Sgt, ir.Ugt)
	default: // GreaterThanOrEqual
		return pick(float, signed, ir.Ge, ir.Sge, ir.Uge)
	}
}

func pick(float bool, signed bool, f ir.Cond, s ir.Cond, u ir.Cond) ir.Cond {
	switch {
	case float:
		return f
	case signed:
		return s
	default:
		return u
	}
}

func (c *Codegen) call(call *ast.FunctionCall) operand {
	symbol := call.Path.Dotify()

	declaration, ok := c.functions[symbol]
	if !ok {
		panic(unsupported(fmt.Sprintf("call to unknown function %q", symbol), call))
	}

	// interpolated strings among the arguments are freed after the call
	mark := len(c.temporaries)

	args := make([]ir.Arg, 0, len(call.Args))
	for i, arg := range call.Args {
		if i < len(declaration.Params) {
			t := declaration.Params[i].Type
			value := c.convert(c.expr(arg, t), t)
			args = append(args, ir.Arg{Type: c.abi(t), Value: value.value})
			continue
		}

		// variadic arguments get C's default argument promotions; string
		// literals go as C strings
		var hint ast.Type
		if _, literal := arg.(*ast.StringLiteral); literal {
			hint = ast.CString
		}
		value := c.expr(arg, hint)
		switch {
		case value.typ == ast.Float32:
			value = c.convert(value, ast.Float64)
		case isInteger(value.typ) && rank(value.typ) < rank(ast.Int32):
			value = c.convert(value, ast.Int32)
		}

		args = append(args, ir.Arg{Type: class(value.typ), Value: value.value})
	}

	variadicAt := -1
	if declaration.Variadic {
		variadicAt = len(declaration.Params)
	}

	result, ok := c.b.Call(c.abi(declaration.Return), ir.Global{Name: symbol}, args, variadicAt)
	c.freeTemporaries(mark)

	if !ok {
		return void
	}

	return operand{value: result, typ: declaration.Return}
}
