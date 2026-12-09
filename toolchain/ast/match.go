package ast

import "blom/tokens"

// Match picks the first arm whose pattern fits the value:
//
//	match shape {
//	    Circle(r) => 3.14 * r * r,
//	    Rect(w, h) if w == h => w * w,
//	    _ => 0.0,
//	}
//
// It is an expression when every arm produces a value.
type Match struct {
	Value Node
	Arms  []*MatchArm
	// Type is the type of the match as an expression (Void when the arms
	// don't all produce a value); set by the analyzer.
	Type Type
	// ArmTypes are the types of the arms' results, including value-producing
	// block arms (Void for arms that don't produce a value).
	ArmTypes []Type
	Loc      tokens.Location
}

func (m Match) Kind() NodeKind {
	return MatchNode
}

func (m Match) Location() tokens.Location {
	return m.Loc
}

// MatchArm is `pattern | pattern if guard => body`.
type MatchArm struct {
	Patterns []*Pattern
	Guard    Node
	Body     Node
	Loc      tokens.Location
}

type PatternKind int

const (
	// `_`
	WildcardPattern PatternKind = iota
	// a name: a unit variant of the matched enum, or else a binding of the
	// whole value (decided by the analyzer)
	NamePattern
	// `Circle(r)`, `Shape::Rect(w, _)`
	VariantPattern
	// `0`, `-1`, `'a'`, `"text"`, `true`
	LiteralPattern
)

type Pattern struct {
	Kind PatternKind
	// Path names the variant or the binding.
	Path    Path
	Fields  []*Pattern
	Literal Node
	// Variant is the index of the matched variant, Binding whether a name
	// pattern binds the value; set by the analyzer.
	Variant int
	Binding bool
	Loc     tokens.Location
}

func (p Pattern) Name() string {
	return p.Path.Last().Value
}
