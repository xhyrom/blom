package consumers

import (
	"blom/tokens"
	"strings"
)

// ConsumeString lexes a string literal whose opening quote was just read,
// decoding escape sequences. An unterminated literal or an unknown escape
// yields an Illegal token whose value describes the problem.
func ConsumeString(lex Lexer) *tokens.Token {
	start := lex.Location().Copy()

	var value strings.Builder

	// depth counts the open `{` of interpolations; their contents are kept
	// raw (including nested string literals) for the parser to lex again
	depth := 0
	quoted := false

	unclosed := func() *tokens.Token {
		return &tokens.Token{Kind: tokens.Illegal, Value: "unclosed '{' in string (write '{{' for a literal brace)", Location: start}
	}

	for {
		if lex.IsEof() {
			if depth > 0 {
				return unclosed()
			}
			return &tokens.Token{Kind: tokens.Illegal, Value: "unterminated string literal", Location: start}
		}

		lex.Advance()
		char := lex.CurrentChar()

		if depth > 0 && char == '\n' {
			// interpolations don't span lines
			return unclosed()
		}

		if depth > 0 {
			value.WriteRune(char)

			switch {
			case char == '\\' && quoted && !lex.IsEof():
				lex.Advance()
				value.WriteRune(lex.CurrentChar())
			case char == '"':
				quoted = !quoted
			case char == '{' && !quoted:
				depth++
			case char == '}' && !quoted:
				depth--
			}
			continue
		}

		switch char {
		case '{':
			value.WriteRune(char)
			if peek(lex, 1) == '{' {
				lex.Advance()
				value.WriteRune('{')
			} else {
				depth = 1
			}
		case '"':
			return &tokens.Token{Kind: tokens.StringLiteral, Value: value.String(), Location: start}
		case '\n':
			lex.NewLine()
			value.WriteRune(char)
		case '\\':
			if lex.IsEof() {
				return &tokens.Token{Kind: tokens.Illegal, Value: "unterminated string literal", Location: start}
			}

			lex.Advance()
			decoded, ok := decodeEscape(lex)
			if !ok {
				return &tokens.Token{Kind: tokens.Illegal, Value: "\\" + string(lex.CurrentChar()), Location: lex.Location().Copy()}
			}
			value.WriteString(decoded)
		default:
			value.WriteRune(char)
		}
	}
}

// decodeEscape decodes the escape whose first character (after the
// backslash) was just read: \n \t \r \0 \a \b \f \v \e \\ \" \' \xHH.
func decodeEscape(lex Lexer) (string, bool) {
	switch lex.CurrentChar() {
	case 'n':
		return "\n", true
	case 't':
		return "\t", true
	case 'r':
		return "\r", true
	case '0':
		return "\x00", true
	case 'a':
		return "\a", true
	case 'b':
		return "\b", true
	case 'f':
		return "\f", true
	case 'v':
		return "\v", true
	case 'e':
		return "\x1b", true
	case '\\':
		return "\\", true
	case '"':
		return "\"", true
	case '\'':
		return "'", true
	case 'x':
		var value byte
		for range 2 {
			digit := peek(lex, 1)
			if !isHexDigit(digit) || digit == '_' {
				return "", false
			}

			lex.Advance()
			value = value*16 + hexValue(digit)
		}

		return string([]byte{value}), true
	}

	return "", false
}

func hexValue(r rune) byte {
	switch {
	case '0' <= r && r <= '9':
		return byte(r - '0')
	case 'a' <= r && r <= 'f':
		return byte(r-'a') + 10
	default:
		return byte(r-'A') + 10
	}
}
