package ast

import (
	"blom/tokens"
	"strings"
)

type Path struct {
	Segments []IdentifierLiteral
	// Variant is set when the path names a unit enum variant used as a
	// value (`Direction::North`).
	Variant *VariantRef
	Loc     tokens.Location
}

func (p Path) Kind() NodeKind {
	return PathNode
}

func (p Path) Location() tokens.Location {
	return p.Loc
}

func (p Path) Last() IdentifierLiteral {
	if len(p.Segments) == 0 {
		return IdentifierLiteral{}
	}

	return p.Segments[len(p.Segments)-1]
}

// Dotify joins the segments with dots, including type arguments
// (`geo.List<i32>.push`); it identifies the function or type.
func (p Path) Dotify() string {
	segments := make([]string, len(p.Segments))
	for i, segment := range p.Segments {
		segments[i] = segment.Display()
	}

	return strings.Join(segments, ".")
}

// Plain joins the segment names without type arguments (`geo.List.push`).
func (p Path) Plain() string {
	segments := make([]string, len(p.Segments))
	for i, segment := range p.Segments {
		segments[i] = segment.Value
	}

	return strings.Join(segments, ".")
}

// HasTypeArgs reports whether any segment carries type arguments.
func (p Path) HasTypeArgs() bool {
	for _, segment := range p.Segments {
		if len(segment.TypeArgs) > 0 {
			return true
		}
	}

	return false
}
