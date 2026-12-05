package consumers

import "blom/tokens"

func ConsumeString(lex Lexer) *tokens.Token {
	startLocation := lex.Location().Copy()

	lex.Advance()
	value := string(lex.CurrentChar())

	lex.Advance()

	for !lex.IsEof() {
		if lex.CurrentChar() == '"' && lex.PreviousChar() != '\\' {
			break
		}

		value += string(lex.CurrentChar())
		lex.Advance()
	}

	return &tokens.Token{
		Kind:     tokens.StringLiteral,
		Value:    string(value),
		Location: startLocation,
	}
}
