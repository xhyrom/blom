package parser

import (
	"blom/ast"
	"blom/tokens"
)

// Parses a return statement that can have a form:
// return <expression>
// return
func (p *Parser) parseReturn() *ast.Return {
	keyword := p.Consume()

	if p.Current().Kind == tokens.Semicolon {
		return &ast.Return{Loc: keyword.Location}
	}

	value := p.parseExpression()

	return &ast.Return{
		Value: value,
		Loc:   keyword.Location,
	}
}
