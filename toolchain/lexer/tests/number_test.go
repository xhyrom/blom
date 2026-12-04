package tests

import (
	"blom/lexer"
	"blom/tokens"
	"testing"
)

func lex(source string) []tokens.Token {
	l := lexer.New("test.blom", source)

	var result []tokens.Token
	for {
		token := l.Next()
		if token.Kind == tokens.Eof {
			return result
		}
		result = append(result, *token)
	}
}

func TestNumbers(t *testing.T) {
	tests := []struct {
		source string
		kinds  []tokens.TokenKind
		values []string
	}{
		{"42", []tokens.TokenKind{tokens.IntLiteral}, []string{"42"}},
		{"1_000;", []tokens.TokenKind{tokens.IntLiteral, tokens.Semicolon}, []string{"1000", ""}},
		{"0xFF_ff", []tokens.TokenKind{tokens.IntLiteral}, []string{"0xFFff"}},
		{"3.14", []tokens.TokenKind{tokens.FloatLiteral}, []string{"3.14"}},
		{"1.5e3;", []tokens.TokenKind{tokens.FloatLiteral, tokens.Semicolon}, []string{"1.5e3", ""}},
		{"2E+8)", []tokens.TokenKind{tokens.IntLiteral, tokens.RightParenthesis}, []string{"2E+8", ""}},
		// not an exponent: identifier follows
		{"2else", []tokens.TokenKind{tokens.IntLiteral, tokens.Else}, []string{"2", "else"}},
		// a range, not a float
		{"1..5", []tokens.TokenKind{tokens.IntLiteral, tokens.Range, tokens.IntLiteral}, []string{"1", "", "5"}},
		// a method call on a literal
		{"5.abs", []tokens.TokenKind{tokens.IntLiteral, tokens.Dot, tokens.Identifier}, []string{"5", "", "abs"}},
		{"0", []tokens.TokenKind{tokens.IntLiteral}, []string{"0"}},
		{"0;", []tokens.TokenKind{tokens.IntLiteral, tokens.Semicolon}, []string{"0", ""}},
	}

	for _, test := range tests {
		t.Run(test.source, func(t *testing.T) {
			got := lex(test.source)
			if len(got) != len(test.kinds) {
				t.Fatalf("got %d tokens %v, want %d", len(got), got, len(test.kinds))
			}

			for i, token := range got {
				if token.Kind != test.kinds[i] {
					t.Errorf("token %d kind = %s, want %s", i, token.Kind, test.kinds[i])
				}
				if test.values[i] != "" && token.Value != test.values[i] {
					t.Errorf("token %d value = %q, want %q", i, token.Value, test.values[i])
				}
			}
		})
	}
}

func TestLocations(t *testing.T) {
	got := lex("fun main() {\n  var x: i32 = 10;\n}")

	want := map[string]tokens.Location{
		"main": {Row: 1, Column: 5, File: "test.blom"},
		"x":    {Row: 2, Column: 7, File: "test.blom"},
		"10":   {Row: 2, Column: 16, File: "test.blom"},
	}

	for _, token := range got {
		if loc, ok := want[token.Value]; ok && token.Location != loc {
			t.Errorf("%q at %v, want %v", token.Value, token.Location, loc)
		}
	}
}
