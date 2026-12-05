package ast

import "blom/tokens"

// WhileLoop runs Block while Condition holds. `for` loops lower to a
// WhileLoop with a Step, which runs after every iteration (also on continue).
type WhileLoop struct {
	Condition Node
	Block     *Block
	Step      Node
	Loc       tokens.Location
}

func (w WhileLoop) Kind() NodeKind {
	return WhileLoopNode
}

func (w WhileLoop) Location() tokens.Location {
	return w.Loc
}
