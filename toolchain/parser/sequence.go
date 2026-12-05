package parser

import (
	"blom/ast"
	"blom/debug"
	"blom/lexer"
	"blom/tokens"
	"strings"
)

// Parses an index or a slice that can have a form:
// <base>[<index>]
// <base>[<low>..<high>], where either bound may be left out
func (p *Parser) parseIndex(base ast.Node) ast.Node {
	open := p.Consume()

	// brackets lift the condition restriction on struct literals
	previous := p.noStructLiteral
	p.noStructLiteral = false
	defer func() { p.noStructLiteral = previous }()

	var low ast.Node
	if p.Current().Kind != tokens.Range {
		low = p.parseExpression()
		if low == nil {
			dbg := debug.NewSourceLocationFromToken(p.Source(), open)
			dbg.ThrowError("Expected an index", true, debug.NewHint("Index with a number", "0"))
		}
	}

	if p.Current().Kind == tokens.Range {
		p.Consume()

		var high ast.Node
		if p.Current().Kind != tokens.RightSquareBracket {
			high = p.parseExpression()
		}

		p.expectClosingBracket()
		return &ast.Slice{Base: base, Low: low, High: high, Loc: open.Location}
	}

	p.expectClosingBracket()
	return &ast.Index{Base: base, Index: low, Loc: open.Location}
}

func (p *Parser) expectClosingBracket() {
	if p.Current().Kind != tokens.RightSquareBracket {
		dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
		dbg.ThrowError("Expected closing bracket", true, debug.NewHint("Did you forget to add a closing bracket?", "]"))
	}
	p.Consume()
}

// atForIn reports whether a `for` loop header is `x in ...` or `i, x in ...`.
func (p *Parser) atForIn() bool {
	if p.Current().Kind != tokens.Identifier || len(p.tokens) < 4 {
		return false
	}

	return p.Peek(1).Kind == tokens.In ||
		(p.Peek(1).Kind == tokens.Comma && p.Peek(2).Kind == tokens.Identifier && p.Peek(3).Kind == tokens.In)
}

// Parses the rest of a for-in loop after `for`:
// <value> in <iterable> { <block> }
// <index>, <value> in <iterable> { <block> }
//
// where <iterable> is a range (`a..b`) or a sequence.
func (p *Parser) parseForIn(keyword tokens.Token) *ast.ForIn {
	loop := &ast.ForIn{Loc: keyword.Location}

	first := p.Consume()
	if p.Current().Kind == tokens.Comma {
		p.Consume()
		loop.Index = &ast.IdentifierLiteral{Value: first.Value, Loc: first.Location}
		first = p.Consume()
	}
	loop.Value = ast.IdentifierLiteral{Value: first.Value, Loc: first.Location}

	p.Consume() // consume `in`

	iterable := p.parseConditionExpression()
	if iterable == nil {
		dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
		dbg.ThrowError("Expected what to iterate over", true, debug.NewHint("Iterate over a range", " 0..10"))
	}

	if p.Current().Kind == tokens.Range {
		dots := p.Consume()
		high := p.parseConditionExpression()
		if high == nil {
			dbg := debug.NewSourceLocationFromToken(p.Source(), dots)
			dbg.ThrowError("Expected the end of the range", true, debug.NewHint("Ranges exclude their end", "10"))
		}

		iterable = &ast.Range{Low: iterable, High: high, Loc: dots.Location}
	}

	loop.Iterable = iterable
	loop.Block = p.parseBlock()

	return loop
}

// parseStringLiteral turns a string token into a literal, or into an
// interpolated string when it embeds `{expressions}`. `{{` and `}}` stand for
// literal braces.
func (p *Parser) parseStringLiteral(token tokens.Token) ast.Node {
	value := token.Value
	if !strings.ContainsAny(value, "{}") {
		return &ast.StringLiteral{Value: value, Loc: token.Location}
	}

	interpolated := &ast.InterpolatedString{Loc: token.Location}
	var text strings.Builder

	flush := func() {
		if text.Len() > 0 {
			interpolated.Parts = append(interpolated.Parts, &ast.StringLiteral{Value: text.String(), Loc: token.Location})
			text.Reset()
		}
	}

	for i := 0; i < len(value); i++ {
		switch {
		case strings.HasPrefix(value[i:], "{{"):
			text.WriteByte('{')
			i++
		case strings.HasPrefix(value[i:], "}}"):
			text.WriteByte('}')
			i++
		case value[i] == '}':
			p.interpolationError(token, i, "Unmatched '}' in string", debug.NewHint("Write '}}' for a literal brace", "}"))
		case value[i] == '{':
			end := closingBrace(value[i:])
			if end < 0 {
				p.interpolationError(token, i, "Unclosed '{' in string", debug.NewHint("Close the interpolation, or write '{{' for a literal brace", "}"))
			}

			flush()
			interpolated.Parts = append(interpolated.Parts, p.parseFormatArgument(token, value[i+1:i+end], i+1))
			i += end
		default:
			text.WriteByte(value[i])
		}
	}

	flush()
	return interpolated
}

// parseFormatArgument parses `expression` or `expression:spec` found at
// byte offset in the literal token.
func (p *Parser) parseFormatArgument(token tokens.Token, source string, offset int) ast.Node {
	expression, spec := source, ""

	// the spec follows the last single ':' outside brackets and strings
	// (not part of a '::' path, nor a struct literal's `field: value`)
	depth, quoted := 0, false
	for i := 0; i < len(source); i++ {
		switch c := source[i]; {
		case quoted && c == '\\':
			i++
		case c == '"':
			quoted = !quoted
		case quoted:
		case c == '(' || c == '[' || c == '{':
			depth++
		case c == ')' || c == ']' || c == '}':
			depth--
		case c == ':' && depth == 0:
			if i+1 < len(source) && source[i+1] == ':' {
				i++ // a path
				continue
			}
			expression, spec = source[:i], source[i+1:]
		}
	}

	if strings.TrimSpace(expression) == "" {
		p.interpolationError(token, offset, "Empty '{}' in string", debug.NewHint("Put an expression inside, or write '{{}}' for literal braces", ""))
	}

	loc := token.Location
	sub := New(p.source)
	lex := lexer.NewAt(p.source, expression, loc.Row, loc.Column+uint64(offset))

	for {
		next := lex.Next()
		if next.Kind == tokens.Illegal {
			dbg := debug.NewSourceLocationFromToken(p.Source(), *next)
			dbg.ThrowError(illegalTokenMessage(next.Value), true)
		}

		sub.tokens = append(sub.tokens, *next)
		if next.Kind == tokens.Eof {
			break
		}
	}

	value := sub.parseExpression()
	if value == nil || !sub.IsEof() {
		p.interpolationError(token, offset, "Invalid expression '"+expression+"' in string", nil)
	}

	return &ast.FormatArgument{
		Value: value,
		Spec:  spec,
		Loc:   tokens.Location{Row: loc.Row, Column: loc.Column + uint64(offset), File: loc.File},
	}
}

func (p *Parser) interpolationError(token tokens.Token, offset int, message string, hint *debug.Hint) {
	loc := token.Location
	dbg := debug.NewSourceLocationAt(p.Source(), tokens.Location{Row: loc.Row, Column: loc.Column + uint64(offset), File: loc.File})
	if hint != nil {
		dbg.ThrowError(message, true, hint)
	}
	dbg.ThrowError(message, true)
}

// Parses an array literal `[a, b, c]` (a trailing comma is allowed).
func (p *Parser) parseArrayLiteral() ast.Node {
	open := p.Consume()

	previous := p.noStructLiteral
	p.noStructLiteral = false
	defer func() { p.noStructLiteral = previous }()

	literal := &ast.ArrayLiteral{Loc: open.Location}

	for p.Current().Kind != tokens.RightSquareBracket {
		element := p.parseExpression()
		if element == nil {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
			dbg.ThrowError("Expected an element", true)
		}
		literal.Elements = append(literal.Elements, element)

		if p.Current().Kind == tokens.Comma {
			p.Consume()
		} else if p.Current().Kind != tokens.RightSquareBracket {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
			dbg.ThrowError("Expected comma or closing bracket", true, debug.NewHint("Separate elements with commas", ","))
		}
	}

	p.Consume()
	return literal
}

// closingBrace returns the offset of the `}` closing the `{` at text[0],
// skipping nested braces and string literals, or -1.
func closingBrace(text string) int {
	depth := 0
	quoted := false

	for i := 0; i < len(text); i++ {
		switch c := text[i]; {
		case quoted && c == '\\':
			i++
		case c == '"':
			quoted = !quoted
		case quoted:
		case c == '{':
			depth++
		case c == '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}

	return -1
}
