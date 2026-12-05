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

	return ast.Void
}
