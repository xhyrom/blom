package types

import (
	"blom/ast"
)

func (a *TypeAnalyzer) analyzeBlock(block *ast.Block) ast.Type {
	a.Scopes.Append()
	defer a.Scopes.Pop()

	for _, statement := range block.Body {
		a.analyzeStatement(statement)
	}

	block.Type = ast.Void
	if block.Value != nil {
		block.Type = a.analyzeExpression(block.Value)
	}
	return block.Type
}
