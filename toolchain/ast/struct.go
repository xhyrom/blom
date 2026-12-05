package ast

import (
	"blom/tokens"
	"strings"
)

// StructDeclaration declares a struct type:
//
//	struct Vec2 { x: f64, y: f64 }
type StructDeclaration struct {
	// Path is the struct's name; the resolver prefixes it with the module
	// namespace (geo::Vec2).
	Path        Path
	Fields      []Argument
	Annotations []Annotation
	// TypeParams names the type parameters of a generic struct
	// (`struct List<T>`); instances have none, their arguments are on the
	// last path segment.
	TypeParams []string
	// Bounds holds the interface each type parameter must implement, nil
	// where there is none.
	Bounds []Type
	// Implements lists the interfaces the struct declares:
	// `struct Version : Comparable<Version>`.
	Implements []Type
	Loc        tokens.Location
}

func (s StructDeclaration) Kind() NodeKind {
	return StructDeclarationNode
}

func (s StructDeclaration) Location() tokens.Location {
	return s.Loc
}

func (s StructDeclaration) HasAnnotation(ty AnnotationType) bool {
	for _, annotation := range s.Annotations {
		if annotation.Type == ty {
			return true
		}
	}

	return false
}

// Type is the type the declaration introduces.
func (s StructDeclaration) Type() StructType {
	last := s.Path.Last()
	return StructType{Name: s.Path.Plain(), Args: InternTypeArgs(last.TypeArgs)}
}

// IsGeneric reports whether the declaration is a template.
func (s StructDeclaration) IsGeneric() bool {
	return len(s.TypeParams) > 0
}

// Field returns the declared field called name.
func (s StructDeclaration) Field(name string) (Argument, int, bool) {
	for i, field := range s.Fields {
		if field.Name.Value == name {
			return field, i, true
		}
	}

	return Argument{}, -1, false
}

// StructType refers to a struct by its (dotted, namespaced) name, with the
// type arguments of a generic instance (`List<i32>`).
type StructType struct {
	Name string
	Args *TypeArgs
}

func (s StructType) Equal(other Type) bool {
	o, ok := other.(StructType)
	return ok && o.Name == s.Name && o.Args == s.Args
}

func (s StructType) String() string {
	return strings.ReplaceAll(s.Name, ".", "::") + s.Args.String()
}

// Key identifies the struct (with its type arguments) in lookups.
func (s StructType) Key() string {
	return s.Name + s.Args.String()
}

// IsGeneric reports whether s is an instance of a generic struct.
func (s StructType) IsGeneric() bool {
	return s.Args != nil
}

func (s StructType) IsPointer() bool       { return false }
func (s StructType) IsFunction() bool      { return false }
func (s StructType) IsEntity() bool        { return true }
func (s StructType) IsNumeric() bool       { return false }
func (s StructType) IsInteger() bool       { return false }
func (s StructType) IsFloatingPoint() bool { return false }
func (s StructType) IsMapToInt() bool      { return false }
func (s StructType) Weight() uint8         { return 0 }

// StructLiteral builds a struct value: `Vec2 { x: 1.0, y: 2.0 }`. Fields that
// are left out are zero.
type StructLiteral struct {
	Type   StructType
	Fields []FieldValue
	Loc    tokens.Location
}

type FieldValue struct {
	Name  IdentifierLiteral
	Value Node
}

func (s StructLiteral) Kind() NodeKind {
	return StructLiteralNode
}

func (s StructLiteral) Location() tokens.Location {
	return s.Loc
}

// SizeOf is the size of a type in bytes: `sizeof(Vec2)`.
type SizeOf struct {
	Type Type
	Loc  tokens.Location
}

func (s SizeOf) Kind() NodeKind {
	return SizeOfNode
}

func (s SizeOf) Location() tokens.Location {
	return s.Loc
}
