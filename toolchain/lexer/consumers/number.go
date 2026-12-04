package consumers

import (
	"blom/tokens"
)

// ConsumeNumber lexes a number literal whose first digit was just read:
//
//	42  1_000  0xff  0b1010  0o17  3.14  1e9  2.5e-3
//
// It never reads past the literal, so `1..5` and `5.abs()` lex as expected.
func ConsumeNumber(lex Lexer) *tokens.Token {
	start := lex.Location().Copy()
	first := lex.CurrentChar()
	value := string(first)

	take := func(accept func(rune) bool) {
		for accept(peek(lex, 1)) {
			lex.Advance()
			if char := lex.CurrentChar(); char != '_' {
				value += string(char)
			}
		}
	}

	if first == '0' {
		var digits func(rune) bool

		switch peek(lex, 1) {
		case 'x', 'X':
			digits = isHexDigit
		case 'b', 'B':
			digits = func(r rune) bool { return r == '0' || r == '1' || r == '_' }
		case 'o', 'O':
			digits = func(r rune) bool { return ('0' <= r && r <= '7') || r == '_' }
		}

		if digits != nil {
			lex.Advance()
			value += string(lex.CurrentChar())
			take(digits)

			return &tokens.Token{Kind: tokens.IntLiteral, Value: value, Location: start}
		}
	}

	take(isDecimalDigit)

	kind := tokens.IntLiteral

	// fraction: only when a digit follows the dot
	if peek(lex, 1) == '.' && isDigit(peek(lex, 2)) {
		lex.Advance()
		value += "."
		take(isDecimalDigit)
		kind = tokens.FloatLiteral
	}

	// exponent: e, optional sign, at least one digit
	if next := peek(lex, 1); next == 'e' || next == 'E' {
		sign := peek(lex, 2)
		hasSign := sign == '+' || sign == '-'

		if isDigit(sign) || (hasSign && isDigit(peek(lex, 3))) {
			lex.Advance()
			value += string(lex.CurrentChar())

			if hasSign {
				lex.Advance()
				value += string(lex.CurrentChar())
			}

			take(isDecimalDigit)
		}
	}

	return &tokens.Token{Kind: kind, Value: value, Location: start}
}

// peek returns the n-th not yet read character (1 = the next one), or 0 at
// the end of the input, without consuming anything.
func peek(lex Lexer, n int) rune {
	advanced := 0
	var char rune

	for advanced < n {
		if lex.IsEof() {
			char = 0
			break
		}

		lex.Advance()
		advanced++
		char = lex.CurrentChar()
	}

	for range advanced {
		lex.Rewind()
	}

	return char
}

func isDigit(r rune) bool {
	return '0' <= r && r <= '9'
}

func isDecimalDigit(r rune) bool {
	return isDigit(r) || r == '_'
}

func isHexDigit(r rune) bool {
	return isDigit(r) || ('a' <= r && r <= 'f') || ('A' <= r && r <= 'F') || r == '_'
}
