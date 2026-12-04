package parser

import (
	"blom/ast"
	"blom/debug"
	"blom/tokens"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

func (p *Parser) parseLiteral() ast.Node {
	switch p.Current().Kind {
	case tokens.CharLiteral:
		token := p.Consume()
		value := []rune(token.Value)[0]
		if len(token.Value) == 1 {
			value = rune(token.Value[0]) // keep bytes like '\xff' intact
		}
		return &ast.CharLiteral{
			Value: value,
			Loc:   token.Location,
		}
	case tokens.StringLiteral:
		token := p.Consume()
		value := token.Value
		return &ast.StringLiteral{
			Value: value,
			Loc:   token.Location,
		}
	case tokens.IntLiteral:
		return parseInt(p)
	case tokens.FloatLiteral:
		return parseFloat(p)
	case tokens.BooleanLiteral:
		token := p.Consume()
		value, _ := strconv.ParseBool(token.Value)
		return &ast.BooleanLiteral{
			Value: value,
			Loc:   token.Location,
		}
	case tokens.Identifier:
		return parseIdentifier(p)
	}

	panic(fmt.Sprintf("unexpected literal %T", p.Current()))
}

func parseInt(p *Parser) ast.Node {
	token := p.Consume()
	value := strings.ReplaceAll(token.Value, "_", "")

	digits, base := value, 10
	if len(value) > 2 && value[0] == '0' {
		switch value[1] {
		case 'x', 'X':
			digits, base = value[2:], 16
		case 'b', 'B':
			digits, base = value[2:], 2
		case 'o', 'O':
			digits, base = value[2:], 8
		}
	}

	if base == 10 && strings.ContainsAny(value, "eE") {
		// scientific notation: an integer when it is a whole number
		f, err := strconv.ParseFloat(value, 64)
		if err != nil {
			invalidNumber(p, token, err)
		}

		if f == math.Trunc(f) && math.Abs(f) <= math.MaxInt64 {
			return &ast.IntLiteral{Value: int64(f), Loc: token.Location}
		}

		return &ast.FloatLiteral{Value: f, Loc: token.Location}
	}

	// literals up to u64::max are allowed; above i64::max they keep their
	// bit pattern and fit an unsigned 64-bit type
	parsed, err := strconv.ParseUint(digits, base, 64)
	if err != nil {
		invalidNumber(p, token, err)
	}

	return &ast.IntLiteral{
		Value: int64(parsed),
		Loc:   token.Location,
	}
}

func invalidNumber(p *Parser, token tokens.Token, err error) {
	reason := "it is not a valid number"
	if errors.Is(err, strconv.ErrRange) {
		reason = "it does not fit in 64 bits"
	}

	dbg := debug.NewSourceLocationAt(p.Source(), token.Location)
	dbg.ThrowError(fmt.Sprintf("Invalid number literal '%s': %s", token.Value, reason), true)
}

func parseFloat(p *Parser) ast.Node {
	token := p.Consume()
	value := token.Value
	cleanValue := strings.Replace(value, "_", "", -1)
	val, err := strconv.ParseFloat(cleanValue, 64)

	if err != nil {
		invalidNumber(p, token, err)
	}

	return &ast.FloatLiteral{
		Value: val,
		Loc:   token.Location,
	}
}

func parseIdentifier(p *Parser) ast.Node {
	token := p.Consume()

	return &ast.IdentifierLiteral{
		Value: token.Value,
		Loc:   token.Location,
	}
}
