package parser

import (
	"blom/ast"
	"blom/debug"
	"blom/tokens"
)

// typeArgsAhead reports whether the tokens starting at the current `<` form a
// type argument list followed by `::`, `(` or `{` — `List<i32>::new()`,
// `max<i64>(a, b)`, `Pair<i32, f64> { ... }` — rather than a comparison.
func (p *Parser) typeArgsAhead() bool {
	if p.Current().Kind != tokens.LessThan {
		return false
	}

	depth := 0
	for i := 0; i < len(p.tokens); i++ {
		switch p.Peek(i).Kind {
		case tokens.LessThan:
			depth++
		case tokens.GreaterThan:
			depth--
		case tokens.DoubleGreaterThan:
			depth -= 2
		case tokens.Identifier, tokens.DoubleColon, tokens.Comma, tokens.Asterisk,
			tokens.LeftSquareBracket, tokens.RightSquareBracket, tokens.IntLiteral:
			continue
		default:
			return false
		}

		if depth < 0 {
			return false
		}

		if depth == 0 {
			if i+1 >= len(p.tokens) {
				return false
			}

			switch p.Peek(i + 1).Kind {
			case tokens.DoubleColon, tokens.LeftParenthesis:
				return true
			case tokens.LeftCurlyBracket:
				return !p.noStructLiteral
			}
			return false
		}
	}

	return false
}

// parseTypeArgs parses `<T, U, ...>`. A `>>` closing two lists at once is
// split.
func (p *Parser) parseTypeArgs() []ast.Type {
	open := p.Consume()

	var args []ast.Type
	for {
		ty, _ := p.parseType()
		args = append(args, ty)

		if p.Current().Kind != tokens.Comma {
			break
		}
		p.Consume()
	}

	p.expectClosingAngle(open)
	return args
}

func (p *Parser) expectClosingAngle(open tokens.Token) {
	switch p.Current().Kind {
	case tokens.GreaterThan:
		p.Consume()
	case tokens.DoubleGreaterThan:
		// `List<List<i32>>`: take one `>` and leave the other
		p.tokens[0].Kind = tokens.GreaterThan
		p.tokens[0].Location.Column++
	default:
		dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
		dbg.ThrowError("Expected '>' to close the type arguments", true, debug.NewHint("Close the list", ">"))
	}
}

// parseTypeParams parses the parameters of a generic declaration with their
// optional bounds: `<T, U>`, `<K : Hashable, V>`, `<T : Comparable<T>>`.
// Bounds has one entry per name (nil without a bound).
func (p *Parser) parseTypeParams() ([]string, []ast.Type) {
	open := p.Consume()

	var names []string
	var bounds []ast.Type
	for {
		if p.Current().Kind != tokens.Identifier {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
			dbg.ThrowError("Expected a type parameter name", true, debug.NewHint("Name the parameter", "T"))
		}

		name := p.Consume()
		for _, existing := range names {
			if existing == name.Value {
				dbg := debug.NewSourceLocationFromToken(p.Source(), name)
				dbg.ThrowError("Type parameter '"+name.Value+"' is declared twice", true)
			}
		}
		names = append(names, name.Value)

		var bound ast.Type
		if p.Current().Kind == tokens.Colon {
			p.Consume()
			bound, _ = p.parseType()
		}
		bounds = append(bounds, bound)

		if p.Current().Kind != tokens.Comma {
			break
		}
		p.Consume()
	}

	p.expectClosingAngle(open)
	return names, bounds
}

// hasBounds reports whether any parameter has a bound.
func hasBounds(bounds []ast.Type) bool {
	for _, bound := range bounds {
		if bound != nil {
			return true
		}
	}
	return false
}

// parseFunctionName parses the path of a function declaration with its type
// parameters: `max<T>`, `List<T>::push`, `geo::Vec2::new`.
func (p *Parser) parseFunctionName() (*ast.Path, []string, []ast.Type, int) {
	var segments []ast.IdentifierLiteral
	var params [][]string
	var bounds [][]ast.Type

	for {
		if p.Current().Kind != tokens.Identifier {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
			dbg.ThrowError("Expected identifier", true, debug.NewHint("Did you forget to add a function name?", " <name>"))
		}

		name := p.Consume()
		segments = append(segments, ast.IdentifierLiteral{Value: name.Value, Loc: name.Location})

		var segmentParams []string
		var segmentBounds []ast.Type
		if p.Current().Kind == tokens.LessThan {
			segmentParams, segmentBounds = p.parseTypeParams()
		}
		params = append(params, segmentParams)
		bounds = append(bounds, segmentBounds)

		if p.Current().Kind != tokens.DoubleColon {
			break
		}
		p.Consume()
	}

	// only the owner type and the function itself may be generic
	for i, segmentParams := range params {
		if len(segmentParams) > 0 && i < len(params)-2 {
			dbg := debug.NewSourceLocationAt(p.Source(), segments[i].Loc)
			dbg.ThrowError("Only the function and the type it belongs to can have type parameters", true)
		}
	}

	var typeParams []string
	var typeBounds []ast.Type
	owner := 0
	if len(params) >= 2 {
		owner = len(params[len(params)-2])
		typeParams = append(typeParams, params[len(params)-2]...)
		typeBounds = append(typeBounds, bounds[len(bounds)-2]...)
	}
	typeParams = append(typeParams, params[len(params)-1]...)
	typeBounds = append(typeBounds, bounds[len(bounds)-1]...)
	if !hasBounds(typeBounds) {
		typeBounds = nil
	}

	last := segments[len(segments)-1]
	return &ast.Path{Segments: segments, Loc: last.Loc}, typeParams, typeBounds, owner
}
