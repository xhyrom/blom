package ast

import (
	"blom/tokens"
	"fmt"
)

type Argument struct {
	Name IdentifierLiteral
	Type Type
	// Default is the expression used when the caller omits this argument.
	Default Node
	Loc     tokens.Location
}

func (arg Argument) Location() tokens.Location {
	return arg.Loc
}

func (arg Argument) String() string {
	return fmt.Sprintf("%s: %s", arg.Name.Value, arg.Type)
}
