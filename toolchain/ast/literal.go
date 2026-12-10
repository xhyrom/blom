package ast

import (
	"blom/tokens"
)

type IdentifierLiteral struct {
	Value string
	// TypeArgs are explicit type arguments in a path: `List<i32>::new`,
	// `max<i64>(a, b)`.
	TypeArgs []Type
	// Variant is set when the name is a unit variant of the prelude's
	// enums (`None`).
	Variant *VariantRef
	Loc     tokens.Location
}

// Display formats the segment with its type arguments.
func (l IdentifierLiteral) Display() string {
	return l.Value + InternTypeArgs(l.TypeArgs).String()
}

func (l IdentifierLiteral) Kind() NodeKind {
	return IdentifierNode
}

func (l IdentifierLiteral) Location() tokens.Location {
	return l.Loc
}

type CharLiteral struct {
	Value rune
	Loc   tokens.Location
}

func (l CharLiteral) Kind() NodeKind {
	return CharNode
}

func (l CharLiteral) Location() tokens.Location {
	return l.Loc
}

type StringLiteral struct {
	Value string
	Loc   tokens.Location
}

func (l StringLiteral) Kind() NodeKind {
	return StringNode
}

func (l StringLiteral) Location() tokens.Location {
	return l.Loc
}

type IntLiteral struct {
	Value int64
	// Magnitude preserves the exact unsigned value written in the source,
	// including integers above i64::max whose Value is their bit pattern.
	Magnitude uint64
	Loc       tokens.Location
}

func (l IntLiteral) Kind() NodeKind {
	return IntNode
}

func (l IntLiteral) Location() tokens.Location {
	return l.Loc
}

type FloatLiteral struct {
	Value float64
	Loc   tokens.Location
}

func (l FloatLiteral) Kind() NodeKind {
	return FloatNode
}

func (l FloatLiteral) Location() tokens.Location {
	return l.Loc
}

type BooleanLiteral struct {
	Value bool
	Loc   tokens.Location
}

func (l BooleanLiteral) Kind() NodeKind {
	return BooleanNode
}

func (l BooleanLiteral) Location() tokens.Location {
	return l.Loc
}
