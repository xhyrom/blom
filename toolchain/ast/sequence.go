package ast

import (
	"blom/tokens"
	"fmt"
)

// Index reads one element: `s[i]`, `p[i]`.
type Index struct {
	Base  Node
	Index Node
	Loc   tokens.Location
}

func (i Index) Kind() NodeKind {
	return IndexNode
}

func (i Index) Location() tokens.Location {
	return i.Loc
}

// Slice takes a view of a range of elements: `s[a..b]`, `s[a..]`, `s[..b]`.
// Low and High are nil when left out.
type Slice struct {
	Base Node
	Low  Node
	High Node
	Loc  tokens.Location
}

func (s Slice) Kind() NodeKind {
	return SliceNode
}

func (s Slice) Location() tokens.Location {
	return s.Loc
}

// Range is `low..high` (high excluded); it appears in `for x in a..b`.
type Range struct {
	Low  Node
	High Node
	Loc  tokens.Location
}

func (r Range) Kind() NodeKind {
	return RangeNode
}

func (r Range) Location() tokens.Location {
	return r.Loc
}

// ForIn iterates over a range or a sequence:
//
//	for x in 0..10 { }
//	for c in text { }
//	for i, c in text { }
type ForIn struct {
	// Index is the optional position variable (`i` in `for i, c in s`).
	Index    *IdentifierLiteral
	Value    IdentifierLiteral
	Iterable Node
	Block    *Block
	// Lowered is set by the analyzer when the loop iterates a user type
	// through its iter()/next() methods; it then replaces the loop.
	Lowered Node
	Loc     tokens.Location
}

func (f ForIn) Kind() NodeKind {
	return ForInNode
}

func (f ForIn) Location() tokens.Location {
	return f.Loc
}

// InterpolatedString is a string literal with embedded expressions:
// "x = {x}, pi = {pi:.2}". Parts are *StringLiteral and *FormatArgument.
type InterpolatedString struct {
	Parts []Node
	Loc   tokens.Location
}

func (s InterpolatedString) Kind() NodeKind {
	return InterpolatedStringNode
}

func (s InterpolatedString) Location() tokens.Location {
	return s.Loc
}

// FormatArgument is one `{value:spec}` of an interpolated string; Spec is
// the optional printf-like format (`.2`, `5`, `x`, `-8`).
type FormatArgument struct {
	Value Node
	Spec  string
	Loc   tokens.Location
}

func (f FormatArgument) Kind() NodeKind {
	return FormatArgumentNode
}

func (f FormatArgument) Location() tokens.Location {
	return f.Loc
}

// ArrayType is a fixed number of elements stored inline: `[4]i32`.
type ArrayType struct {
	Element Type
	Length  uint64
}

func (a ArrayType) Equal(other Type) bool {
	o, ok := other.(ArrayType)
	return ok && o.Length == a.Length && o.Element.Equal(a.Element)
}

func (a ArrayType) String() string {
	return fmt.Sprintf("[%d]%s", a.Length, a.Element)
}

func (a ArrayType) IsPointer() bool       { return false }
func (a ArrayType) IsFunction() bool      { return false }
func (a ArrayType) IsEntity() bool        { return true }
func (a ArrayType) IsNumeric() bool       { return false }
func (a ArrayType) IsInteger() bool       { return false }
func (a ArrayType) IsFloatingPoint() bool { return false }
func (a ArrayType) IsMapToInt() bool      { return false }
func (a ArrayType) Weight() uint8         { return 0 }

// SliceType is a view {pointer, length} into elements stored elsewhere:
// `[]i32`.
type SliceType struct {
	Element Type
}

func (s SliceType) Equal(other Type) bool {
	o, ok := other.(SliceType)
	return ok && o.Element.Equal(s.Element)
}

func (s SliceType) String() string {
	return "[]" + s.Element.String()
}

func (s SliceType) IsPointer() bool       { return false }
func (s SliceType) IsFunction() bool      { return false }
func (s SliceType) IsEntity() bool        { return true }
func (s SliceType) IsNumeric() bool       { return false }
func (s SliceType) IsInteger() bool       { return false }
func (s SliceType) IsFloatingPoint() bool { return false }
func (s SliceType) IsMapToInt() bool      { return false }
func (s SliceType) Weight() uint8         { return 0 }

// ArrayLiteral lists the elements of an array: `[1, 2, 3]`.
type ArrayLiteral struct {
	Elements []Node
	Loc      tokens.Location
}

func (a ArrayLiteral) Kind() NodeKind {
	return ArrayLiteralNode
}

func (a ArrayLiteral) Location() tokens.Location {
	return a.Loc
}
