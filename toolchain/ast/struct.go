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
	Loc         tokens.Location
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
	return StructType{Name: s.Path.Dotify()}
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

// StructType refers to a struct by its (dotted, namespaced) name.
type StructType struct {
	Name string
}

func (s StructType) Equal(other Type) bool {
	o, ok := other.(StructType)
	return ok && o.Name == s.Name
}

func (s StructType) String() string {
	return strings.ReplaceAll(s.Name, ".", "::")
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
