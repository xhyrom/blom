package parser

import (
	"blom/ast"
	"blom/debug"
	"blom/tokens"
)

// Parses a type, for example:
// - i32
// - u8*
// - i64**
func (p *Parser) parseType() (ast.Type, tokens.Location) {
	if p.Current().Kind != tokens.Identifier {
		dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
		dbg.ThrowError("Expected identifier", true, debug.NewHint("Did you forget to add a type name?", " i32"))
	}

	token := p.Consume()

	str := token.Value

	// `*` after a type makes it a pointer, unless an operand follows: then it
	// is a multiplication, as in `x as i64 * 2`
	for p.Current().Kind == tokens.Asterisk && !startsOperand(p.Peek(1).Kind) {
		str += "*"
		token = p.Consume()
	}

	ty, err := ast.ParseType(str)
	if err != nil {
		dbg := debug.NewSourceLocation(p.Source(), token.Location.Row, token.Location.Column)
		dbg.ThrowError(err.Error(), true)
	}

	return ty, token.Location
}

func startsOperand(kind tokens.TokenKind) bool {
	switch kind {
	case tokens.Identifier, tokens.IntLiteral, tokens.FloatLiteral, tokens.CharLiteral,
		tokens.StringLiteral, tokens.BooleanLiteral, tokens.LeftParenthesis:
		return true
	}

	return false
}
