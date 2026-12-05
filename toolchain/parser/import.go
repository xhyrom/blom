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

	// `import @public ...` re-exports what it imports
	p.collectAnnotations()
	public := false
	for _, annotation := range p.extractAnnotations() {
		if annotation.Type != ast.Public {
			dbg := debug.NewSourceLocationAt(p.Source(), annotation.Loc)
			dbg.ThrowError("Imports only take the @public annotation", true)
		}
		public = true
	}

	var path strings.Builder

	for !p.IsEof() && (p.Current().Kind == tokens.Identifier ||
		p.Current().Kind == tokens.Dot ||
		p.Current().Kind == tokens.Slash) {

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

	imp := &ast.Import{Path: path.String(), Public: public, Loc: keyword.Location}

	if p.Current().Kind == tokens.DoubleColon {
		p.Consume()
		p.parseImportItems(imp)
		return imp
	}

	alias := ""
	if p.Current().Kind == tokens.As {
		p.Consume()

		if p.Current().Kind != tokens.Identifier {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
			dbg.ThrowError("Expected module alias after 'as'", true, debug.NewHint("Name the module", " name"))
		}

		alias = p.Consume().Value
	}

	imp.Alias = alias
	return imp
}

// parseImportItems parses what follows `::` in an import: `name`,
// `name as alias`, `{a, b as c}` or `*`.
func (p *Parser) parseImportItems(imp *ast.Import) {
	switch p.Current().Kind {
	case tokens.Asterisk:
		p.Consume()
		imp.Glob = true
	case tokens.LeftCurlyBracket:
		p.Consume()
		for p.Current().Kind != tokens.RightCurlyBracket {
			imp.Items = append(imp.Items, p.parseImportItem())

			if p.Current().Kind == tokens.Comma {
				p.Consume()
			} else if p.Current().Kind != tokens.RightCurlyBracket {
				dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
				dbg.ThrowError("Expected comma or closing bracket", true, debug.NewHint("Separate the names with commas", ","))
			}
		}
		p.Consume()

		if len(imp.Items) == 0 {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
			dbg.ThrowError("Expected names to import", true)
		}
	default:
		imp.Items = append(imp.Items, p.parseImportItem())
	}
}

func (p *Parser) parseImportItem() ast.ImportItem {
	if p.Current().Kind != tokens.Identifier {
		dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
		dbg.ThrowError("Expected a name to import", true, debug.NewHint("Import a public function or type, or * for all of them", " Name"))
	}

	name := p.Consume()
	item := ast.ImportItem{Name: name.Value, Loc: name.Location}

	if p.Current().Kind == tokens.As {
		p.Consume()
		if p.Current().Kind != tokens.Identifier {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
			dbg.ThrowError("Expected a name after 'as'", true)
		}
		item.Alias = p.Consume().Value
	}

	return item
}
