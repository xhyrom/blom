package parser

import (
	"blom/ast"
	"blom/debug"
	"blom/tokens"
)

func (p *Parser) parseDefer() ast.Node {
	keyword := p.Consume()

	if p.Current().Kind == tokens.LeftCurlyBracket {
		return &ast.Defer{Body: p.parseBlock(), Loc: keyword.Location}
	}

	body := p.parseExpression()
	if _, ok := body.(ast.Call); !ok {
		dbg := debug.NewSourceLocationAt(p.Source(), keyword.Location)
		if body != nil {
			dbg = debug.NewSourceLocationFromNode(p.Source(), body)
		}
		dbg.ThrowError("defer body must be a function call or block", true)
	}

	if p.IsEof() || p.Current().Kind != tokens.Semicolon {
		dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
		dbg.ThrowError("Expected semicolon", true, debug.NewHint("Did you forget to add a semicolon?", ";"))
	}
	p.Consume()

	return &ast.Defer{Body: body, Loc: keyword.Location}
}
