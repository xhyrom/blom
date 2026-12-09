package qbe

import (
	"blom/ast"
	"blom/tokens"
	"fmt"
	"regexp"
	"strings"

	"github.com/xhyrom/blom/qbe/ir"
)

// Sequences (strings for now) are fat values {ptr: l, len: l} in memory,
// handled by address like structs.

func (c *Codegen) fatType() *ir.Aggregate {
	if c.fat == nil {
		c.fat = c.module.AddType(&ir.Aggregate{Name: "blom_fat", Fields: []ir.Field{{Type: ir.Long}, {Type: ir.Long}}})
	}

	return c.fat
}

// arrayType is the QBE aggregate of an array type.
func (c *Codegen) arrayType(t ast.ArrayType) *ir.Aggregate {
	name := c.aggregateName(t.String())
	if existing := c.module.Type(name); existing != nil {
		return existing
	}

	if t.Length == 0 {
		return c.module.AddType(&ir.Aggregate{Name: name, Opaque: 1, Alignment: c.align(t.Element)})
	}

	return c.module.AddType(&ir.Aggregate{Name: name, Fields: []ir.Field{{Type: c.fieldType(t.Element), Count: t.Length}}})
}

// sequencePointer and sequenceLength read the parts of any sequence value:
// arrays are their own storage, strings and slices are fat values.
func (c *Codegen) sequencePointer(sequence operand) ir.Value {
	if isArray(sequence.typ) {
		return sequence.value
	}

	return c.fatPointer(sequence.value)
}

func (c *Codegen) sequenceLength(sequence operand) ir.Value {
	if array, ok := sequence.typ.(ast.ArrayType); ok {
		return ir.Int(int64(array.Length))
	}

	return c.fatLength(sequence.value)
}

func (c *Codegen) fatPointer(fat ir.Value) ir.Value {
	return c.b.Load(ir.Long, fat)
}

func (c *Codegen) fatLength(fat ir.Value) ir.Value {
	return c.b.Load(ir.Long, c.offset(fat, 8))
}

// makeFat builds a fat value of type t in a fresh stack slot.
func (c *Codegen) makeFat(pointer ir.Value, length ir.Value, t ast.Type) operand {
	slot := c.slot("fat", t)
	c.b.Store(ir.Long, pointer, slot)
	c.b.Store(ir.Long, length, c.offset(slot, 8))
	return operand{value: slot, typ: t}
}

// elementOf returns the element type of a sequence type.
func elementOf(t ast.Type) ast.Type {
	switch t := t.(type) {
	case ast.ArrayType:
		return t.Element
	case ast.SliceType:
		return t.Element
	}

	if t == ast.String {
		return ast.Char
	}

	panic(fmt.Sprintf("codegen: %s is not a sequence (this is a compiler bug)", t))
}

func (c *Codegen) builtinMethod(call *ast.MethodCall) operand {
	receiver := c.expr(call.Callee.(*ast.Field).Base, nil)

	switch call.Builtin {
	case "len":
		return operand{value: c.sequenceLength(receiver), typ: ast.Int64}
	case "variant":
		return operand{value: c.tag(receiver.value), typ: ast.Int32}
	case "ptr":
		element := elementOf(receiver.typ)
		if element == ast.Char {
			element = ast.UnsignedInt8
		}
		return operand{value: c.sequencePointer(receiver), typ: ast.NewPointer(element)}
	}

	panic(unsupported("builtin method "+call.Builtin, call))
}

// indexAddress returns the address of base[index] and the element type,
// checking the bounds of sequences.
func (c *Codegen) indexAddress(node *ast.Index) (ir.Value, ast.Type) {
	base := c.expr(node.Base, nil)
	index := c.convert(c.expr(node.Index, ast.Int64), ast.Int64).value

	if pointer, ok := base.typ.(ast.PointerType); ok {
		return c.elementAddress(base.value, index, pointer.Inner), pointer.Inner
	}

	element := elementOf(base.typ)
	length := c.sequenceLength(base)

	inside := c.b.Compare(ir.Long, ir.Ult, index, length)
	c.check(inside, "blom.index_out_of_bounds", []ir.Arg{{Type: ir.Long, Value: index}, {Type: ir.Long, Value: length}})

	return c.elementAddress(c.sequencePointer(base), index, element), element
}

func (c *Codegen) elementAddress(pointer ir.Value, index ir.Value, element ast.Type) ir.Value {
	offset := index
	if size := int64(c.size(element)); size != 1 {
		offset = c.b.Binary(ir.Long, ir.Mul, index, ir.Int(size))
	}

	return c.b.Binary(ir.Long, ir.Add, pointer, offset)
}

func (c *Codegen) slice(node *ast.Slice) operand {
	base := c.expr(node.Base, nil)

	// p[low..high] trusts the caller about the memory behind p
	if pointer, ok := base.typ.(ast.PointerType); ok {
		low := ir.Value(ir.Int(0))
		if node.Low != nil {
			low = c.convert(c.expr(node.Low, ast.Int64), ast.Int64).value
		}
		high := c.convert(c.expr(node.High, ast.Int64), ast.Int64).value

		start := c.elementAddress(base.value, low, pointer.Inner)
		return c.makeFat(start, c.b.Binary(ir.Long, ir.Sub, high, low), ast.SliceType{Element: pointer.Inner})
	}

	element := elementOf(base.typ)
	length := c.sequenceLength(base)
	result := base.typ
	if base.typ != ast.String {
		result = ast.SliceType{Element: element}
	}

	var low, high ir.Value = ir.Int(0), length
	if node.Low != nil {
		low = c.convert(c.expr(node.Low, ast.Int64), ast.Int64).value
	}
	if node.High != nil {
		high = c.convert(c.expr(node.High, ast.Int64), ast.Int64).value
	}

	// 0 <= low <= high <= length, as unsigned comparisons
	ordered := c.b.Compare(ir.Long, ir.Ule, low, high)
	fits := c.b.Compare(ir.Long, ir.Ule, high, length)
	c.check(c.b.Binary(ir.Word, ir.And, ordered, fits), "blom.slice_out_of_bounds", []ir.Arg{
		{Type: ir.Long, Value: low}, {Type: ir.Long, Value: high}, {Type: ir.Long, Value: length},
	})

	pointer := c.elementAddress(c.sequencePointer(base), low, element)
	return c.makeFat(pointer, c.b.Binary(ir.Long, ir.Sub, high, low), result)
}

// check continues when ok is non-zero and otherwise calls the runtime helper
// fail (which aborts).
func (c *Codegen) check(ok ir.Value, fail string, args []ir.Arg) {
	pass := c.b.Label("check.ok")
	failed := c.b.Label("check.fail")

	c.b.Jnz(ok, pass, failed)
	c.b.StartBlock(failed)
	c.useRuntime(fail)
	c.b.Call(nil, ir.Global{Name: fail}, args, ir.NotVariadic)
	c.b.Hlt()
	c.b.StartBlock(pass)
}

// stringEqual compares two strings by content.
func (c *Codegen) stringEqual(left ir.Value, right ir.Value) ir.Value {
	c.useRuntime("blom.string_equal")
	equal, _ := c.b.Call(ir.Word, ir.Global{Name: "blom.string_equal"}, []ir.Arg{
		{Type: ir.Long, Value: left}, {Type: ir.Long, Value: right},
	}, ir.NotVariadic)
	return equal
}

// stringCompare orders two strings: negative, zero or positive.
func (c *Codegen) stringCompare(left ir.Value, right ir.Value) ir.Value {
	c.useRuntime("blom.string_compare")
	order, _ := c.b.Call(ir.Word, ir.Global{Name: "blom.string_compare"}, []ir.Arg{
		{Type: ir.Long, Value: left}, {Type: ir.Long, Value: right},
	}, ir.NotVariadic)
	return order
}

// useRuntime emits a runtime helper function the first time it is needed.
func (c *Codegen) useRuntime(name string) {
	if c.runtime[name] {
		return
	}
	c.runtime[name] = true

	fn := &ir.Function{Name: name}
	b := ir.NewBuilder(fn)
	b.StartBlock("start")

	fail := func(message string, params ...string) {
		args := []ir.Arg{{Type: ir.Word, Value: ir.Int(2)}, {Type: ir.Long, Value: c.cstrLiteral(message)}}
		for _, param := range params {
			temp := b.Temp(param)
			fn.Params = append(fn.Params, ir.Param{Type: ir.Long, Name: temp})
			args = append(args, ir.Arg{Type: ir.Long, Value: temp})
		}

		// flush what the program printed so far, then report and abort
		b.Call(ir.Word, ir.Global{Name: "fflush"}, []ir.Arg{{Type: ir.Long, Value: ir.Int(0)}}, ir.NotVariadic)
		b.Call(ir.Word, ir.Global{Name: "dprintf"}, args, 2)
		b.Call(nil, ir.Global{Name: "abort"}, nil, ir.NotVariadic)
		b.Hlt()
	}

	switch name {
	case "blom.empty_interface":
		fail("blom: method called on an empty interface value\n")
	case "blom.index_out_of_bounds":
		fail("blom: index %ld out of bounds for length %ld\n", "index", "length")
	case "blom.slice_out_of_bounds":
		fail("blom: slice %ld..%ld out of bounds for length %ld\n", "low", "high", "length")
	case "blom.string_equal":
		left, right := b.Temp("left"), b.Temp("right")
		fn.Params = []ir.Param{{Type: ir.Long, Name: left}, {Type: ir.Long, Name: right}}
		fn.Return = ir.Word

		leftLength := b.Load(ir.Long, b.Binary(ir.Long, ir.Add, left, ir.Int(8)))
		rightLength := b.Load(ir.Long, b.Binary(ir.Long, ir.Add, right, ir.Int(8)))

		compare, different := b.Label("compare"), b.Label("different")
		b.Jnz(b.Compare(ir.Long, ir.Eq, leftLength, rightLength), compare, different)

		b.StartBlock(different)
		b.Ret(ir.Int(0))

		b.StartBlock(compare)
		result, _ := b.Call(ir.Word, ir.Global{Name: "memcmp"}, []ir.Arg{
			{Type: ir.Long, Value: b.Load(ir.Long, left)},
			{Type: ir.Long, Value: b.Load(ir.Long, right)},
			{Type: ir.Long, Value: leftLength},
		}, ir.NotVariadic)
		b.Ret(b.Compare(ir.Word, ir.Eq, result, ir.Int(0)))
	case "blom.string_compare":
		// memcmp over the common prefix, then the shorter string first
		left, right := b.Temp("left"), b.Temp("right")
		fn.Params = []ir.Param{{Type: ir.Long, Name: left}, {Type: ir.Long, Name: right}}
		fn.Return = ir.Word

		leftLength := b.Load(ir.Long, b.Binary(ir.Long, ir.Add, left, ir.Int(8)))
		rightLength := b.Load(ir.Long, b.Binary(ir.Long, ir.Add, right, ir.Int(8)))

		shorterLeft, shorterRight, compare := b.Label("left"), b.Label("right"), b.Label("compare")
		b.Jnz(b.Compare(ir.Long, ir.Slt, leftLength, rightLength), shorterLeft, shorterRight)
		b.StartBlock(shorterLeft)
		b.Jmp(compare)
		b.StartBlock(shorterRight)
		b.Jmp(compare)
		b.StartBlock(compare)
		common := b.Phi(ir.Long, ir.PhiArg{Label: shorterLeft, Value: leftLength}, ir.PhiArg{Label: shorterRight, Value: rightLength})

		order, _ := b.Call(ir.Word, ir.Global{Name: "memcmp"}, []ir.Arg{
			{Type: ir.Long, Value: b.Load(ir.Long, left)},
			{Type: ir.Long, Value: b.Load(ir.Long, right)},
			{Type: ir.Long, Value: common},
		}, ir.NotVariadic)

		differ, byLength := b.Label("differ"), b.Label("length")
		b.Jnz(order, differ, byLength)
		b.StartBlock(differ)
		b.Ret(order)
		b.StartBlock(byLength)
		longer := b.Compare(ir.Long, ir.Sgt, leftLength, rightLength)
		shorter := b.Compare(ir.Long, ir.Slt, leftLength, rightLength)
		b.Ret(b.Binary(ir.Word, ir.Sub, longer, shorter))
	default:
		panic("codegen: unknown runtime helper " + name)
	}

	c.module.AddFunction(fn)
}

var spec = regexp.MustCompile(`^([-+ #0]*)([0-9]*)(\.[0-9]+)?([xXoe]?)$`)

// interpolate builds an interpolated string on the heap with snprintf. The
// buffer is freed after the call the string is passed to.
func (c *Codegen) interpolate(node *ast.InterpolatedString) operand {
	var format strings.Builder
	var args []ir.Arg

	for _, part := range node.Parts {
		switch part := part.(type) {
		case *ast.StringLiteral:
			format.WriteString(strings.ReplaceAll(part.Value, "%", "%%"))
		case *ast.FormatArgument:
			conversion, values := c.formatArgument(part)
			format.WriteString(conversion)
			args = append(args, values...)
		}
	}

	pattern := c.cstrLiteral(format.String())
	snprintf := ir.Global{Name: "snprintf"}

	measure := append([]ir.Arg{{Type: ir.Long, Value: ir.Int(0)}, {Type: ir.Long, Value: ir.Int(0)}, {Type: ir.Long, Value: pattern}}, args...)
	written, _ := c.b.Call(ir.Word, snprintf, measure, 3)

	length := c.b.Convert(ir.ExtSW, ir.Long, written)
	size := c.b.Binary(ir.Long, ir.Add, length, ir.Int(1))
	buffer, _ := c.b.Call(ir.Long, ir.Global{Name: "malloc"}, []ir.Arg{{Type: ir.Long, Value: size}}, ir.NotVariadic)

	fill := append([]ir.Arg{{Type: ir.Long, Value: buffer}, {Type: ir.Long, Value: size}, {Type: ir.Long, Value: pattern}}, args...)
	c.b.Call(ir.Word, snprintf, fill, 3)

	c.temporaries = append(c.temporaries, buffer)
	return c.makeFat(buffer, length, ast.String)
}

// formatArgument returns the printf conversion for one `{value:spec}` and
// the arguments it consumes.
func (c *Codegen) formatArgument(argument *ast.FormatArgument) (string, []ir.Arg) {
	value := c.expr(argument.Value, nil)
	parts := spec.FindStringSubmatch(argument.Spec) // validated by the analyzer
	flags, width, precision, letter := parts[1], parts[2], parts[3], parts[4]
	prefix := "%" + flags + width

	switch t := value.typ; {
	case t == ast.String:
		length := c.b.Copy(ir.Word, c.fatLength(value.value))
		return prefix + ".*s", []ir.Arg{{Type: ir.Word, Value: length}, {Type: ir.Long, Value: c.fatPointer(value.value)}}
	case t == ast.CString:
		return prefix + precision + "s", []ir.Arg{{Type: ir.Long, Value: value.value}}
	case t == ast.Boolean:
		return prefix + "s", []ir.Arg{{Type: ir.Long, Value: c.boolText(value.value)}}
	case t == ast.Char:
		return prefix + "c", []ir.Arg{{Type: ir.Word, Value: value.value}}
	case isFloat(t):
		value = c.convert(value, ast.Float64)
		conversion := "g"
		switch {
		case letter == "e":
			conversion = "e"
		case precision != "":
			conversion = "f"
		}
		return prefix + precision + conversion, []ir.Arg{{Type: ir.Double, Value: value.value}}
	case isInteger(t):
		size := ""
		if class(t) == ir.Long {
			size = "l"
		} else if isSigned(t) {
			value = c.convert(value, ast.Int32)
		} else {
			value = c.convert(value, ast.UnsignedInt32)
		}

		conversion := "d"
		switch {
		case letter == "x" || letter == "X" || letter == "o":
			conversion = letter
		case !isSigned(t):
			conversion = "u"
		}
		return prefix + precision + size + conversion, []ir.Arg{{Type: class(t), Value: value.value}}
	default:
		return prefix + "p", []ir.Arg{{Type: ir.Long, Value: value.value}}
	}
}

// boolText returns the C string "true" or "false" for a boolean word.
func (c *Codegen) boolText(value ir.Value) ir.Value {
	yes, no, end := c.b.Label("bool.true"), c.b.Label("bool.false"), c.b.Label("bool.end")

	c.b.Jnz(value, yes, no)
	c.b.StartBlock(yes)
	c.b.Jmp(end)
	c.b.StartBlock(no)
	c.b.Jmp(end)
	c.b.StartBlock(end)

	return c.b.Phi(ir.Long, ir.PhiArg{Label: yes, Value: c.cstrLiteral("true")}, ir.PhiArg{Label: no, Value: c.cstrLiteral("false")})
}

// freeTemporaries frees the interpolated strings created since mark.
func (c *Codegen) freeTemporaries(mark int) {
	for _, buffer := range c.temporaries[mark:] {
		c.b.Call(nil, ir.Global{Name: "free"}, []ir.Arg{{Type: ir.Long, Value: buffer}}, ir.NotVariadic)
	}

	c.temporaries = c.temporaries[:mark]
}

func (c *Codegen) forIn(node *ast.ForIn) {
	c.scopes.Append()
	defer c.scopes.Pop()

	cond := c.b.Label("for.cond")
	body := c.b.Label("for.body")
	step := c.b.Label("for.step")
	end := c.b.Label("for.end")

	// the position (a range's value, or the index into a sequence)
	var counter ir.Value
	var counterType ast.Type
	var limit ir.Value
	var sequence operand

	if r, ok := node.Iterable.(*ast.Range); ok {
		var low, high operand
		if isUntyped(r.Low) && !isUntyped(r.High) {
			high = c.expr(r.High, nil)
			low = c.expr(r.Low, high.typ)
		} else {
			low = c.expr(r.Low, nil)
			high = c.expr(r.High, low.typ)
		}

		counterType = common(low.typ, high.typ)
		counter = c.local(node.Value.Value, counterType)
		c.store(counterType, c.convert(low, counterType).value, counter)
		limit = c.convert(high, counterType).value
	} else {
		// evaluate the sequence once and keep a view of it (arrays aren't
		// copied: the loop sees the array itself)
		iterable := c.expr(node.Iterable, nil)
		if array, ok := iterable.typ.(ast.ArrayType); ok {
			iterable = c.convert(iterable, ast.SliceType{Element: array.Element})
		}
		sequence = operand{value: c.slot("seq", iterable.typ), typ: iterable.typ}
		c.store(iterable.typ, iterable.value, sequence.value)

		counterType = ast.Int64
		if node.Index != nil {
			counter = c.local(node.Index.Value, ast.Int64)
		} else {
			counter = c.slot("index", ast.Int64)
		}
		c.b.Store(ir.Long, ir.Int(0), counter)
		limit = c.fatLength(sequence.value)
	}

	c.jumpUnlessTerminated(cond)
	c.b.StartBlock(cond)
	position := c.load(counterType, counter)
	c.b.Jnz(c.b.Compare(class(counterType), comparison(tokens.LessThan, counterType), position, limit), body, end)

	c.b.StartBlock(body)
	if node.Iterable != nil && sequence.value != nil {
		element := elementOf(sequence.typ)
		address := c.elementAddress(c.fatPointer(sequence.value), position, element)
		slot := c.local(node.Value.Value, element)
		c.store(element, c.load(element, address), slot)
	}

	c.loops = append(c.loops, loop{continueLabel: step, breakLabel: end, deferDepth: len(c.defers)})
	c.block(node.Block)
	c.loops = c.loops[:len(c.loops)-1]

	c.jumpUnlessTerminated(step)
	c.b.StartBlock(step)
	next := c.b.Binary(class(counterType), ir.Add, c.load(counterType, counter), ir.Int(1))
	c.store(counterType, c.normalize(operand{value: next, typ: counterType}).value, counter)
	c.b.Jmp(cond)

	c.b.StartBlock(end)
}

// arrayLiteral stores the elements in a fresh stack slot. With an array or
// slice hint the elements take its element type.
func (c *Codegen) arrayLiteral(literal *ast.ArrayLiteral, hint ast.Type) operand {
	var element ast.Type
	switch hint := hint.(type) {
	case ast.ArrayType:
		element = hint.Element
	case ast.SliceType:
		element = hint.Element
	}

	values := make([]operand, len(literal.Elements))
	for i, node := range literal.Elements {
		values[i] = c.expr(node, element)
	}

	if element == nil {
		// the common type of the elements; untyped literals adapt to typed
		// elements
		fromLiteral := false
		for i, value := range values {
			untyped := isUntyped(literal.Elements[i])

			switch {
			case element == nil:
				element, fromLiteral = value.typ, untyped
			case fromLiteral && !untyped:
				element, fromLiteral = value.typ, false
			case rank(value.typ) > 0 && rank(element) > 0:
				element = common(element, value.typ)
			}
		}
	}

	array := ast.ArrayType{Element: element, Length: uint64(len(values))}
	slot := c.slot("array", array)

	for i, value := range values {
		address := c.elementAddress(slot, ir.Int(int64(i)), element)
		c.store(element, c.convert(value, element).value, address)
	}

	result := operand{value: slot, typ: array}
	if slice, ok := hint.(ast.SliceType); ok {
		return c.convert(result, slice)
	}

	return result
}
