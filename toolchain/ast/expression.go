package ast

import "blom/tokens"

type BinaryExpression struct {
	Left     Node
	Right    Node
	Operator tokens.TokenKind
	// Resolved replaces the expression when the analyzer maps an operator
	// on structs to a method (`a == b` -> `a.equals(b)`).
	Resolved Node
	Loc      tokens.Location
}

func (b BinaryExpression) Kind() NodeKind {
	return BinaryExpressionNode
}

func (b BinaryExpression) Location() tokens.Location {
	return b.Loc
}

type UnaryExpression struct {
	Operand  Node
	Operator tokens.TokenKind
	Loc      tokens.Location
}

func (u UnaryExpression) Kind() NodeKind {
	return UnaryExpressionNode
}

func (u UnaryExpression) Location() tokens.Location {
	return u.Loc
}

// Assignment stores Right into Left. A compound assignment (`a += b`) has
// Operator set to its binary operator (`+`); plain `=` leaves it zero.
type Assignment struct {
	Left     Node
	Right    Node
	Operator tokens.TokenKind
	Loc      tokens.Location
}

// IsCompound reports whether the assignment is a compound one like `+=`.
func (a Assignment) IsCompound() bool {
	var plain tokens.TokenKind
	return a.Operator != plain
}

// Cast converts Value to Type: `x as i64`.
type Cast struct {
	Value Node
	Type  Type
	Loc   tokens.Location
}

func (c Cast) Kind() NodeKind {
	return CastNode
}

func (c Cast) Location() tokens.Location {
	return c.Loc
}

func (a Assignment) Kind() NodeKind {
	return AssignmentNode
}

func (a Assignment) Location() tokens.Location {
	return a.Loc
}

type GroupedExpression struct {
	Expression Node
	Loc        tokens.Location
}

func (g GroupedExpression) Kind() NodeKind {
	return GroupedExpressionNode
}

func (g GroupedExpression) Location() tokens.Location {
	return g.Loc
}
