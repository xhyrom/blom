package types

import (
	"blom/ast"
	"blom/debug"
	"fmt"
)

func (a *TypeAnalyzer) analyzeIf(expression *ast.If) ast.Type {
	conditionType := a.analyzeExpression(expression.Condition)
	if conditionType != ast.Boolean {
		dbg := debug.NewSourceLocationFromNode(a.Source, expression.Condition)
		dbg.ThrowError(
			fmt.Sprintf(
				"Condition requires a 'boolean' type, but got '%s'",
				conditionType,
			),
			true,
		)
	}

	thenType := a.analyzeBlock(expression.Then)
	if expression.Else == nil {
		expression.Type = ast.Void
		if normallyCompletes(expression.Then) && thenType != ast.Void {
			dbg := debug.NewSourceLocationAt(a.Source, expression.Location())
			dbg.ThrowError("If expression with a value-producing then branch requires an else branch", true)
		}
		return expression.Type
	}

	elseType := a.analyzeBlock(expression.Else)
	thenCompletes := normallyCompletes(expression.Then)
	elseCompletes := normallyCompletes(expression.Else)

	switch {
	case !thenCompletes && !elseCompletes:
		expression.Type = ast.Void
	case !thenCompletes:
		expression.Type = elseType
	case !elseCompletes:
		expression.Type = thenType
	case thenType == ast.Void && elseType == ast.Void:
		expression.Type = ast.Void
	case thenType == ast.Void || elseType == ast.Void:
		dbg := debug.NewSourceLocationAt(a.Source, expression.Location())
		dbg.ThrowError("If expression cannot combine a void branch with a value-producing branch", true)
	default:
		result, ok := a.joinBranchTypes(expression.Then, thenType, expression.Else, elseType)
		if !ok {
			dbg := debug.NewSourceLocationAt(a.Source, expression.Location())
			dbg.ThrowError(
				fmt.Sprintf("If branches have incompatible result types: '%s' and '%s'", thenType, elseType),
				true,
			)
		}
		expression.Type = result
	}

	keepVoidElseIfInBody(expression.Else)
	return expression.Type
}

// The statement compiler predates value tails. A wholly void synthetic else-if
// is still a statement, so retain its legacy shape for that compiler; valued
// else-if chains stay in Block.Value for expression lowering.
func keepVoidElseIfInBody(block *ast.Block) {
	if block == nil || block.Type != ast.Void || len(block.Body) != 0 {
		return
	}
	nested, ok := block.Value.(*ast.If)
	if !ok || nested.Type != ast.Void {
		return
	}
	block.Body = []ast.Node{nested}
	block.Value = nil
}
