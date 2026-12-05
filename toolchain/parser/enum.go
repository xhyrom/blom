package parser

import (
	"blom/ast"
	"blom/debug"
	"blom/tokens"
)

// Parses an enum declaration that can have a form:
// enum ?(<annotations>) <name> ?<T, ...> ?(: <interfaces>) { <variant>, ... }
//
// where a variant is `Name` or `Name(<type>, ...)`.
//
// Example:
//
//	enum @public Option<T> {
//	    Some(T),
//	    None,
//	}
func (p *Parser) parseEnum() *ast.StructDeclaration {
	keyword := p.Consume()
	p.collectAnnotations()

	if p.Current().Kind != tokens.Identifier {
		dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
		dbg.ThrowError("Expected enum name", true, debug.NewHint("Name the enum", " Name"))
	}
	name := p.Consume()

	declaration := &ast.StructDeclaration{
		Path: ast.Path{
			Segments: []ast.IdentifierLiteral{{Value: name.Value, Loc: name.Location}},
			Loc:      name.Location,
		},
		Annotations: p.extractAnnotations(),
		Variants:    []ast.Variant{},
		Loc:         keyword.Location,
	}

	if p.Current().Kind == tokens.LessThan {
		declaration.TypeParams, declaration.Bounds = p.parseTypeParams()
		if !hasBounds(declaration.Bounds) {
			declaration.Bounds = nil
		}
	}

	if p.Current().Kind == tokens.Colon {
		p.Consume()
		for {
			implemented, _ := p.parseType()
			declaration.Implements = append(declaration.Implements, implemented)
			if p.Current().Kind != tokens.Comma {
				break
			}
			p.Consume()
		}
	}

	if p.Current().Kind != tokens.LeftCurlyBracket {
		dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
		dbg.ThrowError("Expected opening bracket", true, debug.NewHint("Did you forget to add an opening bracket?", " {"))
	}
	p.Consume()

	for p.Current().Kind != tokens.RightCurlyBracket {
		if p.Current().Kind != tokens.Identifier {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
			dbg.ThrowError("Expected a variant name", true, debug.NewHint("Name the variant", " Name"))
		}

		variantName := p.Consume()
		if _, exists := declaration.Variant(variantName.Value); exists {
			dbg := debug.NewSourceLocationFromToken(p.Source(), variantName)
			dbg.ThrowError("Variant '"+variantName.Value+"' is declared twice", true)
		}

		variant := ast.Variant{Name: ast.IdentifierLiteral{Value: variantName.Value, Loc: variantName.Location}}

		if p.Current().Kind == tokens.LeftParenthesis {
			p.Consume()
			for p.Current().Kind != tokens.RightParenthesis {
				field, _ := p.parseType()
				variant.Fields = append(variant.Fields, field)
				if p.Current().Kind == tokens.Comma {
					p.Consume()
				} else if p.Current().Kind != tokens.RightParenthesis {
					dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
					dbg.ThrowError("Expected comma or closing parenthesis", true)
				}
			}
			p.Consume()
		}

		declaration.Variants = append(declaration.Variants, variant)

		if p.Current().Kind == tokens.Comma {
			p.Consume()
		} else if p.Current().Kind != tokens.RightCurlyBracket {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
			dbg.ThrowError("Expected comma or closing bracket", true, debug.NewHint("Separate the variants with commas", ","))
		}
	}
	p.Consume()

	if len(declaration.Variants) == 0 {
		dbg := debug.NewSourceLocationFromToken(p.Source(), name)
		dbg.ThrowError("An enum needs at least one variant", true)
	}

	return declaration
}

// Parses a match that can have a form:
// match <value> { <pattern> ?(| <pattern>) ?(if <guard>) => <expression>, ... }
func (p *Parser) parseMatch() *ast.Match {
	keyword := p.Consume()

	value := p.parseConditionExpression()
	if value == nil {
		dbg := debug.NewSourceLocationFromToken(p.Source(), keyword)
		dbg.ThrowError("Expected the value to match", true)
	}

	if p.Current().Kind != tokens.LeftCurlyBracket {
		dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
		dbg.ThrowError("Expected opening bracket", true, debug.NewHint("List the arms in brackets", " {"))
	}
	p.Consume()

	previous := p.noStructLiteral
	p.noStructLiteral = false
	defer func() { p.noStructLiteral = previous }()

	match := &ast.Match{Value: value, Loc: keyword.Location}

	for p.Current().Kind != tokens.RightCurlyBracket {
		if p.IsEof() {
			dbg := debug.NewSourceLocationFromToken(p.Source(), keyword)
			dbg.ThrowError("Expected closing bracket of the match", true, debug.NewHint("Close the match", "}"))
		}

		arm := &ast.MatchArm{Loc: p.Current().Location}
		for {
			arm.Patterns = append(arm.Patterns, p.parsePattern())
			if p.Current().Kind != tokens.VerticalLine {
				break
			}
			p.Consume()
		}

		if p.Current().Kind == tokens.If {
			p.Consume()
			arm.Guard = p.parseExpression()
		}

		if p.Current().Kind != tokens.FatArrow {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
			dbg.ThrowError("Expected '=>' after the pattern", true, debug.NewHint("Follow the pattern with its result", " =>"))
		}
		p.Consume()

		if p.Current().Kind == tokens.LeftCurlyBracket {
			// a block ends the arm: nothing may continue it
			arm.Body = p.parseBlock()
		} else {
			arm.Body = p.parseExpression()
		}
		if arm.Body == nil {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
			dbg.ThrowError("Expected the arm's result", true, debug.NewHint("Give an expression or a block", " { }"))
		}

		match.Arms = append(match.Arms, arm)

		if p.Current().Kind == tokens.Comma {
			p.Consume()
		} else if p.Current().Kind != tokens.RightCurlyBracket && arm.Body.Kind() != ast.BlockNode {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
			dbg.ThrowError("Expected comma or closing bracket", true, debug.NewHint("Separate the arms with commas", ","))
		}
	}
	p.Consume()

	if len(match.Arms) == 0 {
		dbg := debug.NewSourceLocationFromToken(p.Source(), keyword)
		dbg.ThrowError("A match needs at least one arm", true)
	}

	return match
}

// parsePattern parses one pattern: `_`, a literal, a name, or a variant
// with field patterns.
func (p *Parser) parsePattern() *ast.Pattern {
	start := p.Current()

	switch start.Kind {
	case tokens.IntLiteral, tokens.FloatLiteral, tokens.CharLiteral, tokens.StringLiteral, tokens.BooleanLiteral:
		return &ast.Pattern{Kind: ast.LiteralPattern, Literal: p.parseLiteral(), Loc: start.Location}
	case tokens.Minus:
		p.Consume()
		if p.Current().Kind != tokens.IntLiteral && p.Current().Kind != tokens.FloatLiteral {
			dbg := debug.NewSourceLocationFromToken(p.Source(), start)
			dbg.ThrowError("Expected a number after '-'", true)
		}
		literal := &ast.UnaryExpression{Operator: tokens.Minus, Operand: p.parseLiteral(), Loc: start.Location}
		return &ast.Pattern{Kind: ast.LiteralPattern, Literal: literal, Loc: start.Location}
	case tokens.Identifier:
		if start.Value == "_" {
			p.Consume()
			return &ast.Pattern{Kind: ast.WildcardPattern, Loc: start.Location}
		}

		var segments []ast.IdentifierLiteral
		for {
			name := p.Consume()
			segments = append(segments, ast.IdentifierLiteral{Value: name.Value, Loc: name.Location})
			if p.Current().Kind != tokens.DoubleColon || p.Peek(1).Kind != tokens.Identifier {
				break
			}
			p.Consume()
		}

		pattern := &ast.Pattern{Kind: ast.NamePattern, Path: ast.Path{Segments: segments, Loc: start.Location}, Loc: start.Location}
		if len(segments) > 1 {
			pattern.Kind = ast.VariantPattern
		}

		if p.Current().Kind == tokens.LeftParenthesis {
			pattern.Kind = ast.VariantPattern
			p.Consume()
			for p.Current().Kind != tokens.RightParenthesis {
				pattern.Fields = append(pattern.Fields, p.parsePattern())
				if p.Current().Kind == tokens.Comma {
					p.Consume()
				} else if p.Current().Kind != tokens.RightParenthesis {
					dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
					dbg.ThrowError("Expected comma or closing parenthesis", true)
				}
			}
			p.Consume()
		}

		return pattern
	}

	dbg := debug.NewSourceLocationFromToken(p.Source(), start)
	dbg.ThrowError("Expected a pattern", true, debug.NewHint("Match a variant, a literal or anything with _", "_"))
	return nil
}
