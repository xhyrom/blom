package tokens

import (
	"fmt"
	"slices"
)

type TokenKind int

const (
	Eof TokenKind = iota
	Illegal

	// Identifiers and literals
	Identifier
	CharLiteral
	StringLiteral
	IntLiteral
	FloatLiteral
	BooleanLiteral

	// Statements
	Assign
	PlusAssign
	MinusAssign
	AsteriskAssign
	SlashAssign
	PercentAssign
	AmpersandAssign
	VerticalLineAssign
	CircumflexAssign
	DoubleLessThanAssign
	DoubleGreaterThanAssign
	If
	Else
	For
	While

	// Operators
	Equals
	NotEquals
	Plus
	Minus
	Asterisk
	Slash
	PercentSign
	Ampersand
	VerticalLine
	CircumflexAccent
	Tilde
	Not
	And
	Or
	LessThan
	DoubleLessThan
	LessThanOrEqual
	GreaterThan
	DoubleGreaterThan
	GreaterThanOrEqual

	// Delimiters
	Dot
	Range
	Ellipsis
	Comma
	Colon
	DoubleColon
	Semicolon
	AtMark
	LeftParenthesis
	RightParenthesis
	LeftSquareBracket
	RightSquareBracket
	LeftCurlyBracket
	RightCurlyBracket

	// Keywords
	Fun
	Return
	Val
	Var
	Import
	Break
	Continue
	Defer
	As
	Struct
	SizeOf
	In
	Interface
	Enum
	Match
	FatArrow
)

var tokens = []string{
	Eof:                     "EOF",
	Illegal:                 "Illegal",
	Identifier:              "Identifier",
	CharLiteral:             "CharLiteral",
	StringLiteral:           "StringLiteral",
	IntLiteral:              "IntLiteral",
	FloatLiteral:            "FloatLiteral",
	BooleanLiteral:          "BooleanLiteral",
	Assign:                  "=",
	PlusAssign:              "+=",
	MinusAssign:             "-=",
	AsteriskAssign:          "*=",
	SlashAssign:             "/=",
	PercentAssign:           "%=",
	AmpersandAssign:         "&=",
	VerticalLineAssign:      "|=",
	CircumflexAssign:        "^=",
	DoubleLessThanAssign:    "<<=",
	DoubleGreaterThanAssign: ">>=",
	If:                      "if",
	Else:                    "else",
	For:                     "for",
	While:                   "while",
	Equals:                  "==",
	NotEquals:               "!=",
	Plus:                    "+",
	Minus:                   "-",
	Asterisk:                "*",
	Slash:                   "/",
	PercentSign:             "%",
	Ampersand:               "&",
	VerticalLine:            "|",
	CircumflexAccent:        "^",
	Tilde:                   "~",
	Not:                     "!",
	And:                     "&&",
	Or:                      "||",
	LessThan:                "<",
	DoubleLessThan:          "<<",
	LessThanOrEqual:         "<=",
	GreaterThan:             ">",
	DoubleGreaterThan:       ">>",
	GreaterThanOrEqual:      ">=",
	Dot:                     ".",
	Range:                   "..",
	Ellipsis:                "...",
	Comma:                   ",",
	Colon:                   ":",
	DoubleColon:             "::",
	Semicolon:               ";",
	AtMark:                  "@",
	LeftParenthesis:         "(",
	RightParenthesis:        ")",
	LeftSquareBracket:       "[",
	RightSquareBracket:      "]",
	LeftCurlyBracket:        "{",
	RightCurlyBracket:       "}",
	Fun:                     "fun",
	Return:                  "return",
	Val:                     "val",
	Var:                     "var",
	Import:                  "import",
	Break:                   "break",
	Continue:                "continue",
	Defer:                   "defer",
	As:                      "as",
	Struct:                  "struct",
	SizeOf:                  "sizeof",
	In:                      "in",
	Interface:               "interface",
	Enum:                    "enum",
	Match:                   "match",
	FatArrow:                "=>",
}

var reserved = []string{
	If:        "if",
	Else:      "else",
	For:       "for",
	While:     "while",
	Fun:       "fun",
	Return:    "return",
	Val:       "val",
	Var:       "var",
	Import:    "import",
	Break:     "break",
	Continue:  "continue",
	Defer:     "defer",
	As:        "as",
	Struct:    "struct",
	SizeOf:    "sizeof",
	In:        "in",
	Interface: "interface",
	Enum:      "enum",
	Match:     "match",
	// word spellings of && and ||
	And: "and",
	Or:  "or",
}

// CompoundOperator returns the binary operator of a compound assignment
// (`+=` -> `+`), or false for anything else.
func (t TokenKind) CompoundOperator() (TokenKind, bool) {
	switch t {
	case PlusAssign:
		return Plus, true
	case MinusAssign:
		return Minus, true
	case AsteriskAssign:
		return Asterisk, true
	case SlashAssign:
		return Slash, true
	case PercentAssign:
		return PercentSign, true
	case AmpersandAssign:
		return Ampersand, true
	case VerticalLineAssign:
		return VerticalLine, true
	case CircumflexAssign:
		return CircumflexAccent, true
	case DoubleLessThanAssign:
		return DoubleLessThan, true
	case DoubleGreaterThanAssign:
		return DoubleGreaterThan, true
	}

	return Illegal, false
}

func (t TokenKind) String() string {
	return tokens[t]
}

func FromIdentifier(identifier string) TokenKind {
	if identifier == "true" || identifier == "false" {
		return BooleanLiteral
	}

	index := slices.Index(reserved, identifier)
	if index == -1 {
		return Illegal
	}

	return TokenKind(index)
}

type Precedence int

const (
	LowestPrecedence         Precedence = iota
	AssignPrecedence                    // =
	OrPrecedence                        // or (logical OR)
	AndPrecedence                       // and (logical AND)
	BitwiseOrPrecedence                 // |
	BitwiseXorPrecedence                // ^
	BitwiseAndPrecedence                // &
	EqualityPrecedence                  // == !=
	RelationalPrecedence                // < <= > >=
	InfixPrecedence                     // a name b (calls of @infix functions)
	ShiftPrecedence                     // << >>
	AdditivePrecedence                  // + -
	MultiplicativePrecedence            // * / %
	CastPrecedence                      // as
	UnaryPrecedence                     // unary + - ~ ! & *
	MemberAccessPrecedence              // . :: (highest: member access, namespace)
	HighestPrecedence                   // parentheses, function calls, array indexing
)

func (kind TokenKind) Precedence() Precedence {
	switch kind {
	case Assign, PlusAssign, MinusAssign, AsteriskAssign, SlashAssign, PercentAssign,
		AmpersandAssign, VerticalLineAssign, CircumflexAssign, DoubleLessThanAssign, DoubleGreaterThanAssign:
		return AssignPrecedence
	case Or:
		return OrPrecedence
	case And:
		return AndPrecedence
	case VerticalLine:
		return BitwiseOrPrecedence
	case CircumflexAccent:
		return BitwiseXorPrecedence
	case Ampersand:
		return BitwiseAndPrecedence
	case Equals, NotEquals:
		return EqualityPrecedence
	case LessThan, LessThanOrEqual, GreaterThan, GreaterThanOrEqual:
		return RelationalPrecedence
	case Identifier:
		return InfixPrecedence
	case DoubleLessThan, DoubleGreaterThan:
		return ShiftPrecedence
	case Plus, Minus:
		return AdditivePrecedence
	case Asterisk, Slash, PercentSign:
		return MultiplicativePrecedence
	case As:
		return CastPrecedence
	case Tilde, Not:
		return UnaryPrecedence
	case Dot, DoubleColon:
		return MemberAccessPrecedence
	case LeftParenthesis, LeftSquareBracket:
		return HighestPrecedence
	default:
		return LowestPrecedence
	}
}

type Location struct {
	Row    uint64
	Column uint64
	// File is the source file the location points into ("" when unknown).
	File string
}

func (l *Location) Copy() Location {
	return Location{
		Row:    l.Row,
		Column: l.Column,
		File:   l.File,
	}
}

func (l Location) String() string {
	return fmt.Sprintf("%d:%d", l.Row, l.Column)
}

type Token struct {
	Kind     TokenKind
	Location Location
	// End is the location of the token's last character.
	End   Location
	Value string
}
