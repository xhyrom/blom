package ast

import "blom/tokens"

type Defer struct {
	Body Node
	Loc  tokens.Location
}

func (d Defer) Kind() NodeKind {
	return DeferNode
}

func (d Defer) Location() tokens.Location {
	return d.Loc
}
