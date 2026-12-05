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
	if p.Current().Kind == tokens.LeftSquareBracket {
		return p.parseSequenceType()
	}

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
		// a struct, maybe generic; the resolver qualifies the name and the
		// analyzer checks that it exists
		var args []ast.Type
		if p.Current().Kind == tokens.LessThan {
			args = p.parseTypeArgs()
		}
		ty = ast.StructType{Name: strings.Join(segments, "."), Args: ast.InternTypeArgs(args)}
	}

	// `*` after a type makes it a pointer, unless an operand follows: then it
	// is a multiplication, as in `x as i64 * 2`
	for p.Current().Kind == tokens.Asterisk && !startsOperand(p.Peek(1).Kind) {
		p.Consume()
		ty = ast.NewPointer(ty)
	}

	return ty, location
}

// Parses an array type `[N]T` or a slice type `[]T`.
func (p *Parser) parseSequenceType() (ast.Type, tokens.Location) {
	open := p.Consume()

	if p.Current().Kind == tokens.RightSquareBracket {
		p.Consume()
		element, _ := p.parseType()
		return ast.SliceType{Element: element}, open.Location
	}

	if p.Current().Kind != tokens.IntLiteral {
		dbg := debug.NewSourceLocationFromToken(p.Source(), open)
		dbg.ThrowError("Expected the array length", true, debug.NewHint("Arrays have a constant length, slices have none", "4"))
	}

	length := parseInt(p).(*ast.IntLiteral)
	if length.Value < 0 {
		dbg := debug.NewSourceLocationAt(p.Source(), length.Loc)
		dbg.ThrowError("An array length can't be negative", true)
	}

	p.expectClosingBracket()
	element, _ := p.parseType()

	return ast.ArrayType{Element: element, Length: uint64(length.Value)}, open.Location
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
