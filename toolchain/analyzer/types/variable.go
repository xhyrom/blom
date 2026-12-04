package types

import (
	"blom/ast"
	"blom/debug"
	"fmt"
)

func (a *TypeAnalyzer) analyzeVariableDeclarationStatement(statement *ast.VariableDeclaration) {
	if statement.Type != nil {
		a.validateType(statement.Type, &statement.Name)
	}

	if statement.Init != nil {
		valueType := a.analyzeExpression(statement.Init)

		if statement.Type == nil {
			// `var x = value;` takes the type of the value
			if valueType == ast.Void || valueType == ast.Null {
				dbg := debug.NewSourceLocationFromNode(a.Source, statement.Init)
				dbg.ThrowError(
					fmt.Sprintf("Cannot infer the type of '%s' from a value of type '%s'", statement.Name.Value, valueType),
					true,
				)
			}

			statement.Type = valueType
		}

		if !a.isAssignable(statement.Init, valueType, statement.Type) {
			dbg := debug.NewSourceLocationFromNode(a.Source, statement.Init)
			dbg.ThrowError(
				fmt.Sprintf(
					"Variable '%s' is declared as '%s', but assigned a value of type '%s'",
					statement.Name.Value,
					statement.Type,
					valueType,
				),
				true,
			)
		}
	}

	a.Scopes.Set(statement.Name.Value, &Variable{Type: statement.Type, Mutable: statement.Mutable})
}

func (a *TypeAnalyzer) analyzeAssignment(assignment *ast.Assignment) ast.Type {
	if identifier, variable := a.rootVariable(assignment.Left); identifier != nil {
		if !variable.Mutable {
			dbg := debug.NewSourceLocationFromNode(a.Source, identifier)
			dbg.ThrowError(
				fmt.Sprintf("Cannot assign twice to immutable variable '%s'", identifier.Value),
				true,
				debug.NewHint("Declare the variable with 'var' to make it mutable", ""),
			)
		}
	}

	if !isAddressable(assignment.Left) {
		dbg := debug.NewSourceLocationFromNode(a.Source, assignment.Left)
		dbg.ThrowError("Cannot assign to this expression", true)
	}

	leftType := a.analyzeExpression(assignment.Left)
	rightType := a.analyzeExpression(assignment.Right)

	if assignment.IsCompound() {
		// `a op= b` must type check as `a = a op b`
		result := a.binaryResult(assignment, assignment.Operator, assignment.Left, leftType, assignment.Right, rightType)
		if !a.isAssignable(assignment.Right, result, leftType) {
			dbg := debug.NewSourceLocationFromNode(a.Source, assignment.Right)
			dbg.ThrowError(
				fmt.Sprintf("Cannot store the '%s' result of '%s=' in '%s'", result, assignment.Operator, leftType),
				true,
			)
		}

		return leftType
	}

	if !a.isAssignable(assignment.Right, rightType, leftType) {
		dbg := debug.NewSourceLocationFromNode(a.Source, assignment.Right)
		dbg.ThrowError(
			fmt.Sprintf(
				"Cannot assign value of type '%s' to '%s'",
				rightType,
				leftType,
			),
			true,
		)
	}

	return leftType
}

// isAssignable reports whether value (of type from) may be stored in a slot
// of type to. Numeric literals are untyped: they fit any numeric or char type.
func (a *TypeAnalyzer) isAssignable(value ast.Node, from ast.Type, to ast.Type) bool {
	if from.Equal(to) {
		return true
	}

	if isNumericLiteral(value) && (to.IsNumeric() || to == ast.Char) {
		return true
	}

	return a.canBeImplicitlyCast(from, to)
}
