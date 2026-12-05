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

// Break leaves the innermost loop.
type Break struct {
	Loc tokens.Location
}

func (b Break) Kind() NodeKind {
	return BreakNode
}

func (b Break) Location() tokens.Location {
	return b.Loc
}

// Continue jumps to the next iteration of the innermost loop.
type Continue struct {
	Loc tokens.Location
}

func (c Continue) Kind() NodeKind {
	return ContinueNode
}

func (c Continue) Location() tokens.Location {
	return c.Loc
}

func (w WhileLoop) Kind() NodeKind {
	return WhileLoopNode
}

func (w WhileLoop) Location() tokens.Location {
	return w.Loc
}
