package ast

import (
	"blom/tokens"
	"fmt"
	"strings"
)

type FunctionDeclaration struct {
	Path        Path
	Params      []Argument
	Annotations []Annotation
	Block       *Block

	Variadic bool
	Return   Type

	// TypeParams names the type parameters of a generic function: those of
	// its owner struct first (`T` in `fun List<T>::push`), then its own
	// (`fun max<T>`). Instances have none.
	TypeParams  []string
	OwnerParams int

	// ReadOnlySelf marks a method declared with `&self`: it gets a pointer
	// to its receiver but may not change it (so it works on `val`s).
	ReadOnlySelf bool

	Loc tokens.Location
}

func (f FunctionDeclaration) Kind() NodeKind {
	return FunctionDeclarationNode
}

func (f FunctionDeclaration) Location() tokens.Location {
	return f.Loc
}

func (f FunctionDeclaration) Name() IdentifierLiteral {
	return f.Path.Last()
}

// IsGeneric reports whether the declaration is a template.
func (f FunctionDeclaration) IsGeneric() bool {
	return len(f.TypeParams) > 0
}

func (f FunctionDeclaration) HasAnnotation(ty AnnotationType) bool {
	for _, annotation := range f.Annotations {
		if annotation.Type == ty {
			return true
		}
	}

	return false
}

func (f FunctionDeclaration) String() string {
	args := make([]string, len(f.Params))
	for i, arg := range f.Params {
		args[i] = arg.String()
	}
	return fmt.Sprintf("fn(%s) -> %s", strings.Join(args, ", "), f.Return)
}
