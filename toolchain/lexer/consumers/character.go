package consumers

import "blom/tokens"

// ConsumeCharacter lexes a character literal whose opening quote was just
// read: 'a', '\n', '\x41'.
func ConsumeCharacter(lex Lexer) *tokens.Token {
	start := lex.Location().Copy()

	if lex.IsEof() {
		return &tokens.Token{Kind: tokens.Illegal, Value: "unterminated character literal", Location: start}
	}

	lex.Advance()
	value := string(lex.CurrentChar())

	if value == "\\" {
		if lex.IsEof() {
			return &tokens.Token{Kind: tokens.Illegal, Value: "unterminated character literal", Location: start}
		}

		lex.Advance()
		decoded, ok := decodeEscape(lex)
		if !ok {
			return &tokens.Token{Kind: tokens.Illegal, Value: "\\" + string(lex.CurrentChar()), Location: lex.Location().Copy()}
		}
		value = decoded
	}

	if peek(lex, 1) != '\'' {
		return &tokens.Token{Kind: tokens.Illegal, Value: "character literal must contain exactly one character", Location: start}
	}
	lex.Advance()

	return &tokens.Token{Kind: tokens.CharLiteral, Value: value, Location: start}
}
