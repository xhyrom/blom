package types

import (
	"blom/ast"
	"blom/debug"
	"fmt"
)

func (a *TypeAnalyzer) analyzeWhileLoopStatement(statement *ast.WhileLoop) {
	condition := a.analyzeExpression(statement.Condition)

	if condition != ast.Boolean {
		dbg := debug.NewSourceLocationFromNode(a.Source, statement.Condition)
		dbg.ThrowError(
			fmt.Sprintf(
				"Condition requires a 'boolean' type, but got '%s'",
				condition,
			),
			true,
		)
	}

	a.loopDepth++
	a.analyzeStatement(statement.Block)
	a.loopDepth--

	if statement.Step != nil {
		a.analyzeExpression(statement.Step)
	}
}
