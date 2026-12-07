package parser

import (
	"blom/ast"
	"blom/debug"
	"blom/tokens"
)

// Parses a struct declaration that can have a form:
// struct ?(<annotations>) <name> { <field>: <type>, ... }
//
// Example:
// struct @public Vec2 { x: f64, y: f64 }
func (p *Parser) parseStruct() *ast.StructDeclaration {
	keyword := p.Consume()
	p.collectAnnotations()

	if p.Current().Kind != tokens.Identifier {
		dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
		dbg.ThrowError("Expected struct name", true, debug.NewHint("Name the struct", " Name"))
	}

	name := p.Consume()

	var typeParams []string
	var bounds []ast.Type
	if p.Current().Kind == tokens.LessThan {
		typeParams, bounds = p.parseTypeParams()
		if !hasBounds(bounds) {
			bounds = nil
		}
	}

	// the interfaces it implements: `struct Version : Comparable<Version>`
	var implements []ast.Type
	if p.Current().Kind == tokens.Colon {
		p.Consume()
		for {
			implemented, _ := p.parseType()
			implements = append(implements, implemented)
			if p.Current().Kind != tokens.Comma {
				break
			}
			p.Consume()
		}
	}

	declaration := &ast.StructDeclaration{
		TypeParams: typeParams,
		Bounds:     bounds,
		Implements: implements,
		Path: ast.Path{
			Segments: []ast.IdentifierLiteral{{Value: name.Value, Loc: name.Location}},
			Loc:      name.Location,
		},
		Annotations: p.extractAnnotations(),
		Loc:         keyword.Location,
	}

	if p.Current().Kind != tokens.LeftCurlyBracket {
		dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
		dbg.ThrowError("Expected opening bracket", true, debug.NewHint("Did you forget to add an opening bracket?", " {"))
	}
	p.Consume()

	for p.Current().Kind != tokens.RightCurlyBracket {
		if p.IsEof() {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
			dbg.ThrowError("Expected closing bracket", true, debug.NewHint("Did you forget to close the struct?", " }"))
		}

		field := p.parseArgument()

		if _, _, exists := declaration.Field(field.Name.Value); exists {
			dbg := debug.NewSourceLocationFromNode(p.Source(), &field.Name)
			dbg.ThrowError("Field '"+field.Name.Value+"' is declared twice", true)
		}

		declaration.Fields = append(declaration.Fields, *field)

		if p.Current().Kind == tokens.Comma {
			p.Consume()
		} else if p.Current().Kind != tokens.RightCurlyBracket {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
			dbg.ThrowError("Expected comma or closing bracket", true, debug.NewHint("Separate fields with commas", ","))
		}
	}

	p.Consume() // consume the closing bracket

	return declaration
}

// atStructLiteral reports whether a struct literal starts at the current
// token, which follows a type name: `{ field:` or `{ }`.
func (p *Parser) atStructLiteral() bool {
	if p.noStructLiteral || p.Current().Kind != tokens.LeftCurlyBracket || len(p.tokens) < 3 {
		return false
	}

	next := p.Peek(1).Kind
	return next == tokens.RightCurlyBracket || (next == tokens.Identifier && p.Peek(2).Kind == tokens.Colon)
}

// Parses a struct literal that can have a form:
// <type> { <field>: <value>, ... }
func (p *Parser) parseStructLiteral(name ast.Node) ast.Node {
	var path ast.Path
	switch name := name.(type) {
	case *ast.IdentifierLiteral:
		path = ast.Path{Segments: []ast.IdentifierLiteral{*name}, Loc: name.Loc}
	case *ast.Path:
		path = *name
	}

	literal := &ast.StructLiteral{
		Type: ast.StructType{Name: path.Plain(), Args: ast.InternTypeArgs(path.Last().TypeArgs)},
		Loc:  path.Segments[0].Loc,
	}

	p.Consume() // consume the opening bracket

	// fields may contain struct literals again, even inside a condition
	previous := p.noStructLiteral
	p.noStructLiteral = false
	defer func() { p.noStructLiteral = previous }()

	for p.Current().Kind != tokens.RightCurlyBracket {
		if p.Current().Kind != tokens.Identifier || p.Peek(1).Kind != tokens.Colon {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
			dbg.ThrowError("Expected field name and value", true, debug.NewHint("Initialize a field", " field: value"))
		}

		field := p.Consume()
		p.Consume() // consume the colon

		for _, existing := range literal.Fields {
			if existing.Name.Value == field.Value {
				dbg := debug.NewSourceLocationFromToken(p.Source(), field)
				dbg.ThrowError("Field '"+field.Value+"' is initialized twice", true)
			}
		}

		value := p.parseExpression()
		if value == nil {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
			dbg.ThrowError("Expected a value for field '"+field.Value+"'", true)
		}

		literal.Fields = append(literal.Fields, ast.FieldValue{
			Name:  ast.IdentifierLiteral{Value: field.Value, Loc: field.Location},
			Value: value,
		})

		if p.Current().Kind == tokens.Comma {
			p.Consume()
		} else if p.Current().Kind != tokens.RightCurlyBracket {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
			dbg.ThrowError("Expected comma or closing bracket", true, debug.NewHint("Separate fields with commas", ","))
		}
	}

	p.Consume() // consume the closing bracket

	return literal
}

// Parses `sizeof(<type>)`.
func (p *Parser) parseSizeOf() ast.Node {
	keyword := p.Consume()

	if p.Current().Kind != tokens.LeftParenthesis {
		dbg := debug.NewSourceLocationFromToken(p.Source(), keyword)
		dbg.ThrowError("Expected opening parenthesis", true, debug.NewHint("Put the type in parentheses", "("))
	}
	p.Consume()

	ty, _ := p.parseType()

	if p.Current().Kind != tokens.RightParenthesis {
		dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
		dbg.ThrowError("Expected closing parenthesis", true, debug.NewHint("Did you forget to add a closing parenthesis?", ")"))
	}
	p.Consume()

	return &ast.SizeOf{Type: ty, Loc: keyword.Location}
}
