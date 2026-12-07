package ast

import "blom/tokens"

// InterfaceDeclaration declares the methods a type must have to implement
// it. Methods are written without their receiver:
//
//	interface Shape {
//	    fun area() -> f64;
//	}
//
// and implemented as usual methods: `fun Circle::area(self: Circle) -> f64`.
type InterfaceDeclaration struct {
	Path        Path
	TypeParams  []string
	Methods     []InterfaceMethod
	Annotations []Annotation
	Loc         tokens.Location
}

// InterfaceMethod is a method signature without the receiver.
type InterfaceMethod struct {
	Name   IdentifierLiteral
	Params []Argument
	Return Type
}

func (i InterfaceDeclaration) Kind() NodeKind {
	return InterfaceDeclarationNode
}

func (i InterfaceDeclaration) Location() tokens.Location {
	return i.Loc
}

func (i InterfaceDeclaration) HasAnnotation(ty AnnotationType) bool {
	for _, annotation := range i.Annotations {
		if annotation.Type == ty {
			return true
		}
	}

	return false
}
