package lexer

import (
	"blom/lexer/consumers"
	"blom/lexer/reader"
	"blom/tokens"
	"unicode"
)

type Lexer struct {
	Reader   *reader.Reader
	location *tokens.Location
}

// NewAt lexes content that starts at row:column of file, e.g. an expression
// embedded in a string literal.
func NewAt(file string, content string, row uint64, column uint64) *Lexer {
	lex := New(file, content)
	lex.location.Row = row
	lex.location.Column = column
	return lex
}

func New(file string, content string) *Lexer {
	return &Lexer{
		Reader: reader.New(content),
		location: &tokens.Location{
			Row:    1,
			Column: 0,
			File:   file,
		},
	}
}

// Next returns the next token; at the end of input it keeps returning Eof.
func (lex *Lexer) Next() *tokens.Token {
	token := lex.next()
	if token.End == (tokens.Location{}) {
		token.End = lex.location.Copy()
	}

	return token
}

func (lex *Lexer) next() *tokens.Token {
	char, err := lex.Reader.Read()
	if err != nil {
		return &tokens.Token{
			Kind: tokens.Eof,
			Location: tokens.Location{
				Row:    lex.Location().Row,
				Column: lex.Location().Column + 1,
				File:   lex.Location().File,
			},
		}
	}

	lex.location.Column++

	kind := tokens.Illegal

	switch char {
	case '\n':
		{
			lex.NewLine()
			return lex.Next()
		}
	case '!':
		kind = lex.choose(tokens.Not, '=', tokens.NotEquals)
	case '=':
		kind = lex.choose(tokens.Assign, '=', tokens.Equals, '>', tokens.FatArrow)
	case '+':
		kind = lex.choose(tokens.Plus, '=', tokens.PlusAssign)
	case '-':
		kind = lex.choose(tokens.Minus, '=', tokens.MinusAssign)
	case '*':
		kind = lex.choose(tokens.Asterisk, '=', tokens.AsteriskAssign)
	case '/':
		if lex.match('/') {
			consumers.ConsumeComment(lex)
			return lex.Next()
		}
		kind = lex.choose(tokens.Slash, '=', tokens.SlashAssign)
	case '%':
		kind = lex.choose(tokens.PercentSign, '=', tokens.PercentAssign)
	case '&':
		kind = lex.choose(tokens.Ampersand, '&', tokens.And, '=', tokens.AmpersandAssign)
	case '|':
		kind = lex.choose(tokens.VerticalLine, '|', tokens.Or, '=', tokens.VerticalLineAssign)
	case '^':
		kind = lex.choose(tokens.CircumflexAccent, '=', tokens.CircumflexAssign)
	case '~':
		kind = tokens.Tilde
	case '<':
		if lex.match('<') {
			kind = lex.choose(tokens.DoubleLessThan, '=', tokens.DoubleLessThanAssign)
		} else {
			kind = lex.choose(tokens.LessThan, '=', tokens.LessThanOrEqual)
		}
	case '>':
		if lex.match('>') {
			kind = lex.choose(tokens.DoubleGreaterThan, '=', tokens.DoubleGreaterThanAssign)
		} else {
			kind = lex.choose(tokens.GreaterThan, '=', tokens.GreaterThanOrEqual)
		}
	case '.':
		if lex.match('.') {
			kind = lex.choose(tokens.Range, '.', tokens.Ellipsis)
		} else {
			kind = tokens.Dot
		}
	case ',':
		kind = tokens.Comma
	case ':':
		kind = lex.choose(tokens.Colon, ':', tokens.DoubleColon)
	case ';':
		kind = tokens.Semicolon
	case '@':
		kind = tokens.AtMark
	case '(':
		kind = tokens.LeftParenthesis
	case ')':
		kind = tokens.RightParenthesis
	case '[':
		kind = tokens.LeftSquareBracket
	case ']':
		kind = tokens.RightSquareBracket
	case '{':
		kind = tokens.LeftCurlyBracket
	case '}':
		kind = tokens.RightCurlyBracket
	case '\'':
		return consumers.ConsumeCharacter(lex)
	case '"':
		return consumers.ConsumeString(lex)
	default:
		if unicode.IsSpace(char) {
			return lex.Next()
		} else if unicode.IsDigit(char) {
			return consumers.ConsumeNumber(lex)
		} else if unicode.IsLetter(char) || char == '_' {
			return consumers.ConsumeIdentifier(lex)
		}

		kind = tokens.Illegal
	}

	if kind == tokens.Illegal {
		return &tokens.Token{
			Kind:     tokens.Illegal,
			Value:    string(char),
			Location: lex.location.Copy(),
		}
	}

	return &tokens.Token{
		Kind:     kind,
		Location: lex.location.Copy(),
	}
}

// match consumes the next character if it is r.
func (lex *Lexer) match(r rune) bool {
	next, err := lex.Reader.Peek()
	if err != nil || next != r {
		return false
	}

	lex.Advance()
	return true
}

// choose returns the kind paired with the first of the following characters
// that comes next in the input (consuming it), or fallback if none does.
// Pairs are given as alternating rune, TokenKind arguments.
func (lex *Lexer) choose(fallback tokens.TokenKind, pairs ...any) tokens.TokenKind {
	for i := 0; i+1 < len(pairs); i += 2 {
		if lex.match(pairs[i].(rune)) {
			return pairs[i+1].(tokens.TokenKind)
		}
	}

	return fallback
}

func (lex *Lexer) NewLine() {
	lex.location.Row++
	lex.location.Column = 0
}

func (lex *Lexer) Advance() error {
	_, err := lex.Reader.Peek()
	if err != nil {
		return err
	}

	lex.location.Column++
	lex.Reader.Read()

	return nil
}

func (lex *Lexer) Rewind() {
	lex.Reader.Rewind()
	lex.location.Column--
}

func (lex *Lexer) CurrentChar() rune {
	char, err := lex.Reader.Current()

	if err != nil {
		panic(err)
	}

	return char
}

func (lex *Lexer) PreviousChar() rune {
	char, err := lex.Reader.Previous()

	if err != nil {
		panic(err)
	}

	return char
}

func (lex *Lexer) IsEof() bool {
	_, err := lex.Reader.Peek()

	return err != nil
}

func (lex *Lexer) Location() *tokens.Location {
	return lex.location
}
