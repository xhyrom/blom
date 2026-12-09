package tests

import (
	"blom/tokens"
	"testing"
)

func TestOperators(t *testing.T) {
	tests := []struct {
		source string
		kinds  []tokens.TokenKind
	}{
		{"! != = ==", []tokens.TokenKind{tokens.Not, tokens.NotEquals, tokens.Assign, tokens.Equals}},
		{"&& & &= || | |=", []tokens.TokenKind{tokens.And, tokens.Ampersand, tokens.AmpersandAssign, tokens.Or, tokens.VerticalLine, tokens.VerticalLineAssign}},
		{"and or as break continue defer", []tokens.TokenKind{tokens.And, tokens.Or, tokens.As, tokens.Break, tokens.Continue, tokens.Defer}},
		{"+= -= *= /= %= ^=", []tokens.TokenKind{tokens.PlusAssign, tokens.MinusAssign, tokens.AsteriskAssign, tokens.SlashAssign, tokens.PercentAssign, tokens.CircumflexAssign}},
		{"< <= << <<= > >= >> >>=", []tokens.TokenKind{tokens.LessThan, tokens.LessThanOrEqual, tokens.DoubleLessThan, tokens.DoubleLessThanAssign, tokens.GreaterThan, tokens.GreaterThanOrEqual, tokens.DoubleGreaterThan, tokens.DoubleGreaterThanAssign}},
		{". .. ... : ::", []tokens.TokenKind{tokens.Dot, tokens.Range, tokens.Ellipsis, tokens.Colon, tokens.DoubleColon}},
		{"a // comment\nb", []tokens.TokenKind{tokens.Identifier, tokens.Identifier}},
		// operators at the very end of the input
		{"!", []tokens.TokenKind{tokens.Not}},
		{"<", []tokens.TokenKind{tokens.LessThan}},
		{"x::", []tokens.TokenKind{tokens.Identifier, tokens.DoubleColon}},
	}

	for _, test := range tests {
		t.Run(test.source, func(t *testing.T) {
			got := lex(test.source)
			if len(got) != len(test.kinds) {
				t.Fatalf("got %d tokens %v, want %d", len(got), got, len(test.kinds))
			}

			for i, token := range got {
				if token.Kind != test.kinds[i] {
					t.Errorf("token %d = %s, want %s", i, token.Kind, test.kinds[i])
				}
			}
		})
	}
}

func TestEscapes(t *testing.T) {
	tests := map[string]string{
		`"a\nb"`:      "a\nb",
		`"tab\there"`: "tab\there",
		`"\"q\""`:     `"q"`,
		`"\\"`:        `\`,
		`"\x41\x7a"`:  "Az",
		`"\0\e"`:      "\x00\x1b",
		`'\n'`:        "\n",
		`'\''`:        "'",
	}

	for source, want := range tests {
		got := lex(source)
		if len(got) != 1 || got[0].Value != want {
			t.Errorf("%s lexed to %v, want value %q", source, got, want)
		}
	}

	for _, bad := range []string{`"\q"`, `"open`, `'ab'`} {
		if got := lex(bad); len(got) == 0 || got[0].Kind != tokens.Illegal {
			t.Errorf("%s should be illegal, got %v", bad, got)
		}
	}
}
