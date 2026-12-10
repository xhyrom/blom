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

			if a.isOpenEnum(valueType) {
				a.cantInfer(valueType, statement.Init)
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
				a.conversionHints(valueType, statement.Type, statement.Init)...,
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

	if index, ok := assignment.Left.(*ast.Index); ok && a.analyzeExpression(index.Base) == ast.String {
		dbg := debug.NewSourceLocationFromNode(a.Source, assignment.Left)
		dbg.ThrowError("Strings are immutable", true, debug.NewHint("Build a new string with string::Builder", ""))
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
			a.conversionHints(rightType, leftType, assignment.Right)...,
		)
	}

	return leftType
}

// isAssignable reports whether value (of type from) may be stored in a slot
// of type to. Numeric literals are untyped: they fit any numeric or char type.
func (a *TypeAnalyzer) isAssignable(value ast.Node, from ast.Type, to ast.Type) bool {
	// Literals are range-checked before the same-type shortcut: their
	// inferred type alone cannot prove that the source value fits.
	if isNumericLiteral(value) && !to.IsPointer() && (to.IsNumeric() || to == ast.Char) {
		if to.IsFloatingPoint() {
			if isFloatLiteral(value) {
				return true
			}
			return integerFloatLiteralFits(value, to)
		}
		if isFloatLiteral(value) {
			return false
		}
		fits, known := integerLiteralFits(value, to)
		return known && fits
	}

	if from.Equal(to) {
		return true
	}

	// a variant constructor takes its type arguments from the context
	if a.adoptVariant(value, from, to) {
		return true
	}

	if literal, ok := value.(*ast.ArrayLiteral); ok && a.literalFits(literal, to) {
		return true
	}

	// a pointer to a struct implementing an interface becomes an interface
	// value
	if a.interfaceValue(from, to) {
		return true
	}

	// an array can be viewed as a slice
	if array, ok := from.(ast.ArrayType); ok {
		if slice, ok := to.(ast.SliceType); ok && slice.Element.Equal(array.Element) {
			return true
		}
	}

	// string literals are NUL-terminated, so they double as C strings
	if _, literal := value.(*ast.StringLiteral); literal && to == ast.CString {
		return true
	}

	return a.canBeImplicitlyCast(from, to)
}
