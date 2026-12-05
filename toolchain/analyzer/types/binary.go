package types

import (
	"blom/ast"
	"blom/debug"
	"blom/tokens"
	"fmt"
)

func (a *TypeAnalyzer) analyzeBinaryExpression(expression *ast.BinaryExpression) ast.Type {
	left := a.analyzeExpression(expression.Left)
	right := a.analyzeExpression(expression.Right)

	return a.binaryResult(expression, expression.Operator, expression.Left, left, expression.Right, right)
}

// binaryResult checks `left operator right` and returns its type.
func (a *TypeAnalyzer) binaryResult(at ast.Node, operator tokens.TokenKind, leftNode ast.Node, left ast.Type, rightNode ast.Node, right ast.Type) ast.Type {
	if left.IsEntity() || right.IsEntity() {
		a.mismatch(at, operator, left, right)
	}

	if left == ast.String || right == ast.String {
		// strings compare by content and support nothing else
		if left != right || (operator != tokens.Equals && operator != tokens.NotEquals) {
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

	if !left.Equal(right) &&
		!isNumericLiteral(leftNode) && !isNumericLiteral(rightNode) &&
		!a.canBeImplicitlyCast(left, right) && !a.canBeImplicitlyCast(right, left) {
		a.mismatch(at, operator, left, right)
	}

	switch operator {
	case tokens.Equals, tokens.NotEquals, tokens.LessThan, tokens.LessThanOrEqual, tokens.GreaterThan, tokens.GreaterThanOrEqual:
		return ast.Boolean
	}

	// an untyped literal takes the type of the other operand, otherwise the
	// wider operand wins
	switch {
	case isNumericLiteral(leftNode) && !isNumericLiteral(rightNode):
		return right
	case isNumericLiteral(rightNode) && !isNumericLiteral(leftNode):
		return left
	case right.IsNumeric() && left.IsNumeric() && right.Weight() > left.Weight():
		return right
	}

	return left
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
