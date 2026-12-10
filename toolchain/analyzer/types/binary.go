package types

import (
	"blom/ast"
	"blom/debug"
	"blom/tokens"
	"fmt"
)

func (a *TypeAnalyzer) analyzeBinaryExpression(expression *ast.BinaryExpression) ast.Type {
	if expression.Resolved != nil {
		return a.analyzeExpression(expression.Resolved)
	}

	left := a.analyzeExpression(expression.Left)
	right := a.analyzeExpression(expression.Right)

	if resolved, ok := a.unitEnumEquality(expression, left, right); ok {
		expression.Resolved = resolved
		return a.analyzeExpression(resolved)
	}

	if resolved, ok := a.operatorMethod(expression, left, right); ok {
		expression.Resolved = resolved
		return a.analyzeExpression(resolved)
	}

	return a.binaryResult(expression, expression.Operator, expression.Left, left, expression.Right, right)
}

// binaryResult checks `left operator right` and returns its type.
func (a *TypeAnalyzer) binaryResult(at ast.Node, operator tokens.TokenKind, leftNode ast.Node, left ast.Type, rightNode ast.Node, right ast.Type) ast.Type {
	if left.IsEntity() || right.IsEntity() {
		a.mismatch(at, operator, left, right)
	}

	if left == ast.String || right == ast.String {
		// strings compare by content (and order byte by byte); nothing else
		switch operator {
		case tokens.Equals, tokens.NotEquals, tokens.LessThan, tokens.LessThanOrEqual, tokens.GreaterThan, tokens.GreaterThanOrEqual:
		default:
			a.mismatch(at, operator, left, right)
		}
		if left != right {
			a.mismatch(at, operator, left, right)
		}
		return ast.Boolean
	}

	switch operator {
	case tokens.And, tokens.Or:
		for _, side := range []struct {
			node ast.Node
			ty   ast.Type
		}{{leftNode, left}, {rightNode, right}} {
			if side.ty != ast.Boolean {
				dbg := debug.NewSourceLocationFromNode(a.Source, side.node)
				dbg.ThrowError(
					fmt.Sprintf("Operator '%s' expects 'bool' operands, but got '%s'", operator, side.ty),
					true,
				)
			}
		}

		return ast.Boolean
	case tokens.DoubleLessThan, tokens.DoubleGreaterThan:
		if !isIntegral(left) || !isIntegral(right) {
			a.mismatch(at, operator, left, right)
		}

		return left
	case tokens.Plus, tokens.Minus:
		// pointer arithmetic: pointer ± integer
		if left.IsPointer() && isIntegral(right) {
			return left
		}
	}

	result := left
	if !left.Equal(right) {
		leftLiteral := isNumericLiteral(leftNode) && !isNumericLiteral(rightNode)
		rightLiteral := isNumericLiteral(rightNode) && !isNumericLiteral(leftNode)

		switch {
		case leftLiteral:
			// The literal adopts the other operand's type only if its exact
			// value fits (including float mantissa and signed boundaries).
			if !a.isAssignable(leftNode, left, right) {
				a.mismatch(at, operator, left, right)
			}
			result = right
		case rightLiteral:
			if !a.isAssignable(rightNode, right, left) {
				a.mismatch(at, operator, left, right)
			}
			result = left
		case a.canBeImplicitlyCast(left, right):
			result = right
		case a.canBeImplicitlyCast(right, left):
			result = left
		default:
			a.mismatch(at, operator, left, right)
		}
	}

	switch operator {
	case tokens.Equals, tokens.NotEquals, tokens.LessThan, tokens.LessThanOrEqual, tokens.GreaterThan, tokens.GreaterThanOrEqual:
		return ast.Boolean
	}

	return result
}

func (a *TypeAnalyzer) mismatch(at ast.Node, operator tokens.TokenKind, left ast.Type, right ast.Type) {
	dbg := debug.NewSourceLocationFromNode(a.Source, at)
	dbg.ThrowError(
		fmt.Sprintf("Operator '%s' cannot be applied to '%s' and '%s'", operator, left, right),
		true,
		debug.NewHint("Convert one side explicitly with 'as'", ""),
	)
}

func isIntegral(t ast.Type) bool {
	return t.IsInteger() && !t.IsPointer() || t == ast.Char
}

// operatorMethod maps comparisons of structs to methods: `==` and `!=` call
// `equals(self, other) -> bool`, `<` `<=` `>` `>=` compare the result of
// `compare(self, other) -> i32` with zero.
func (a *TypeAnalyzer) operatorMethod(expression *ast.BinaryExpression, left ast.Type, right ast.Type) (ast.Node, bool) {
	if _, ok := left.(ast.StructType); !ok || !left.Equal(right) {
		return nil, false
	}

	method := ""
	switch expression.Operator {
	case tokens.Equals, tokens.NotEquals:
		method = "equals"
	case tokens.LessThan, tokens.LessThanOrEqual, tokens.GreaterThan, tokens.GreaterThanOrEqual:
		method = "compare"
	default:
		return nil, false
	}

	if len(a.methodsOf(left, method)) == 0 {
		dbg := debug.NewSourceLocationFromNode(a.Source, expression)
		dbg.ThrowError(
			fmt.Sprintf("Operator '%s' on '%s' needs a method '%s'", expression.Operator, left, method),
			true,
			debug.NewHint(map[string]string{
				"equals":  fmt.Sprintf("Declare 'fun %s::equals(self: %s, other: %s) -> bool'", localTypeName(left), localTypeName(left), localTypeName(left)),
				"compare": fmt.Sprintf("Declare 'fun %s::compare(self: %s, other: %s) -> i32' (negative, zero or positive)", localTypeName(left), localTypeName(left), localTypeName(left)),
			}[method], ""),
		)
	}

	loc := expression.Loc
	call := &ast.MethodCall{
		Callee: &ast.Field{Base: expression.Left, Member: &ast.IdentifierLiteral{Value: method, Loc: loc}, Loc: loc},
		Args:   []ast.Node{expression.Right},
		Loc:    loc,
	}

	switch expression.Operator {
	case tokens.Equals:
		return call, true
	case tokens.NotEquals:
		return &ast.UnaryExpression{Operator: tokens.Not, Operand: call, Loc: loc}, true
	}

	return &ast.BinaryExpression{Left: call, Operator: expression.Operator, Right: &ast.IntLiteral{Value: 0, Loc: loc}, Loc: loc}, true
}
