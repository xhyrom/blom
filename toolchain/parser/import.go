package parser

import (
	"blom/ast"
	"blom/debug"
	"blom/tokens"
	"strings"
)

// Parses an import that can have a form:
// import <path>
// import <path> as <alias>
//
// where <path> is a slash separated module path, e.g. `std/io` or `geo/shapes`.
func (p *Parser) parseImport() *ast.Import {
	keyword := p.Consume()

	var path strings.Builder

	for !p.IsEof() && (p.Current().Kind == tokens.Identifier ||
		p.Current().Kind == tokens.Dot ||
		p.Current().Kind == tokens.Slash) {

		if p.Current().Kind == tokens.Identifier && p.Current().Value == "as" && path.Len() > 0 {
			break
		}

		switch p.Current().Kind {
		case tokens.Identifier:
			path.WriteString(p.Consume().Value)
		case tokens.Dot:
			path.WriteString(".")
			p.Consume()
		case tokens.Slash:
			path.WriteString("/")
			p.Consume()
		}
	}

	if path.Len() == 0 {
		dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
		dbg.ThrowError("Expected import path", true,
			debug.NewHint("Import requires a path", " path/to/module"))
	}

	alias := ""
	if p.Current().Kind == tokens.Identifier && p.Current().Value == "as" {
		p.Consume()

		if p.Current().Kind != tokens.Identifier {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
			dbg.ThrowError("Expected module alias after 'as'", true, debug.NewHint("Name the module", " name"))
		}

		alias = p.Consume().Value
	}

	return &ast.Import{
		Path:  path.String(),
		Alias: alias,
		Loc:   keyword.Location,
	}
}
