package types

import (
	"blom/ast"
	"blom/debug"
	"blom/tokens"
	"fmt"
)

func (a *TypeAnalyzer) analyzeUnaryExpression(expression *ast.UnaryExpression) ast.Type {
	operand := a.analyzeExpression(expression.Operand)

	switch expression.Operator {
	case tokens.Plus:
		expectsType(a, expression, operand, "a numeric", isNumeric)
		return operand
	case tokens.Minus:
		expectsType(a, expression, operand, "a numeric", isNumeric)
		return operand
	case tokens.Tilde:
		expectsType(a, expression, operand, "an integer", isInteger)
		return operand
	case tokens.Not:
		expectsType(a, expression, operand, "a 'bool'", isBoolean)
		return ast.Boolean
	case tokens.Ampersand: // address of
		if !isAddressable(expression.Operand) {
			dbg := debug.NewSourceLocationFromNode(a.Source, expression.Operand)
			dbg.ThrowError("Cannot take the address of a temporary value", true, debug.NewHint("Store it in a variable first", ""))
		}
		return ast.NewPointer(operand)
	case tokens.Asterisk: // dereference
		expectsType(a, expression, operand, "a pointer", isPointer)
		return operand.(ast.PointerType).Dereference()
	}

	return ast.Void
}

type TypeCheckFunc func(ast.Type) bool

func expectsType(a *TypeAnalyzer, expression *ast.UnaryExpression, operand ast.Type, name string, checkFunc TypeCheckFunc) {
	if !checkFunc(operand) {
		dbg := debug.NewSourceLocationFromNode(a.Source, expression.Operand)
		dbg.ThrowError(
			fmt.Sprintf(
				"Unary expression '%s' expects %s operand, got '%s'",
				expression.Operator,
				name,
				operand,
			),
			true,
		)
	}
}

func isNumeric(t ast.Type) bool {
	return t.IsNumeric()
}

func isInteger(t ast.Type) bool {
	return t.IsInteger()
}

// isAddressable reports whether node names a memory location.
func isAddressable(node ast.Node) bool {
	switch node := node.(type) {
	case *ast.IdentifierLiteral:
		return true
	case *ast.GroupedExpression:
		return isAddressable(node.Expression)
	case *ast.UnaryExpression:
		return node.Operator == tokens.Asterisk
	case *ast.Field, *ast.Index:
		return true
	}

	return false
}

func isBoolean(t ast.Type) bool {
	return t == ast.Boolean
}

func isPointer(t ast.Type) bool {
	return t.IsPointer()
}
