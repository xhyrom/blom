package types

import (
	"blom/ast"
	"blom/debug"
	"fmt"
)

func (a *TypeAnalyzer) analyzeIdentifier(expression *ast.IdentifierLiteral) ast.Type {
	variable, exists := a.Scopes.GetValue(expression.Value)

	if !exists {
		path := ast.Path{Segments: []ast.IdentifierLiteral{*expression}, Loc: expression.Loc}
		if t, ok := a.analyzeVariantValue(expression, path, &expression.Variant); ok {
			return t
		}

		dbg := debug.NewSourceLocationFromNode(a.Source, expression)
		dbg.ThrowError(
			fmt.Sprintf(
				"Variable '%s' is not declared",
				expression.Value,
			),
			true,
		)
	}

	return variable.Type
}
