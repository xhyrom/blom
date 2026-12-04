package parser

import (
	"blom/ast"
	"blom/debug"
	"blom/tokens"
	"strings"
)

// Parses a type, for example:
// - i32
// - u8*
// - i64**
// - Vec2
// - geo::Vec2*
func (p *Parser) parseType() (ast.Type, tokens.Location) {
	if p.Current().Kind != tokens.Identifier {
		dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
		dbg.ThrowError("Expected a type", true, debug.NewHint("Did you forget to add a type name?", " i32"))
	}

	token := p.Consume()
	location := token.Location

	segments := []string{token.Value}
	for p.Current().Kind == tokens.DoubleColon && p.Peek(1).Kind == tokens.Identifier {
		p.Consume()
		token = p.Consume()
		segments = append(segments, token.Value)
	}

	var ty ast.Type
	if len(segments) == 1 {
		if primitive, err := ast.ParseType(segments[0]); err == nil {
			ty = primitive
		}
	}

	if ty == nil {
		// a struct; the resolver qualifies the name and the analyzer checks
		// that it exists
		ty = ast.StructType{Name: strings.Join(segments, ".")}
	}

	// `*` after a type makes it a pointer, unless an operand follows: then it
	// is a multiplication, as in `x as i64 * 2`
	for p.Current().Kind == tokens.Asterisk && !startsOperand(p.Peek(1).Kind) {
		p.Consume()
		ty = ast.NewPointer(ty)
	}

	return ty, location
}

func startsOperand(kind tokens.TokenKind) bool {
	switch kind {
	case tokens.Identifier, tokens.IntLiteral, tokens.FloatLiteral, tokens.CharLiteral,
		tokens.StringLiteral, tokens.BooleanLiteral, tokens.LeftParenthesis, tokens.SizeOf,
		tokens.Minus, tokens.Not, tokens.Tilde:
		return true
	}

	return false
}
