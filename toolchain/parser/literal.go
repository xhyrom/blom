package parser

import (
	"blom/ast"
	"blom/debug"
	"blom/tokens"
	"errors"
	"fmt"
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
		return p.parseStringLiteral(p.Consume())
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
		// Whole-number scientific notation stays exact. Parsing through
		// float64 would round integers above 2^53 before range checking.
		if magnitude, whole := scientificMagnitude(value); whole {
			return &ast.IntLiteral{Value: int64(magnitude), Magnitude: magnitude, Loc: token.Location}
		}

		f, err := strconv.ParseFloat(value, 64)
		if err != nil {
			invalidNumber(p, token, err)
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
		Value:     int64(parsed),
		Magnitude: parsed,
		Loc:       token.Location,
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
	if strings.ContainsAny(value, "eE") {
		if magnitude, whole := scientificMagnitude(value); whole {
			return &ast.IntLiteral{Value: int64(magnitude), Magnitude: magnitude, Loc: token.Location}
		}
	}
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

// scientificMagnitude parses a whole decimal scientific literal without a
// floating-point intermediate. The boolean is false for fractional values
// and magnitudes above u64::max (which remain float literals).
func scientificMagnitude(value string) (uint64, bool) {
	index := strings.IndexAny(value, "eE")
	if index < 0 {
		return 0, false
	}
	mantissa, exponentText := value[:index], value[index+1:]
	exponent, err := strconv.Atoi(exponentText)
	if err != nil {
		return 0, false
	}

	fraction := 0
	if point := strings.IndexByte(mantissa, '.'); point >= 0 {
		fraction = len(mantissa) - point - 1
		mantissa = mantissa[:point] + mantissa[point+1:]
	}

	scale := fraction - exponent
	if scale > 0 {
		parsed, err := strconv.ParseUint(mantissa, 10, 64)
		if err != nil {
			return 0, false
		}
		if parsed == 0 {
			return 0, true
		}
		if scale > 19 {
			return 0, false
		}

		divisor := uint64(1)
		for range scale {
			divisor *= 10
		}
		if parsed%divisor != 0 {
			return 0, false
		}
		return parsed / divisor, true
	}

	zeros := -scale
	if zeros > 20 || len(mantissa)+zeros > 20 {
		return 0, false
	}
	magnitude, err := strconv.ParseUint(mantissa+strings.Repeat("0", zeros), 10, 64)
	return magnitude, err == nil
}
