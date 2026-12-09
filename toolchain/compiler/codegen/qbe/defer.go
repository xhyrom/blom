package qbe

import "blom/ast"

type deferFrame struct {
	actions []*ast.Defer
}

func (c *Codegen) pushDeferFrame() {
	c.defers = append(c.defers, deferFrame{})
}

func (c *Codegen) popDeferFrame() deferFrame {
	last := len(c.defers) - 1
	frame := c.defers[last]
	c.defers = c.defers[:last]
	return frame
}

func (c *Codegen) registerDefer(node *ast.Defer) {
	last := len(c.defers) - 1
	c.defers[last].actions = append(c.defers[last].actions, node)
}

func (c *Codegen) emitDefersTo(depth int) {
	if c.b.Terminated() {
		return
	}

	for i := len(c.defers) - 1; i >= depth; i-- {
		c.emitDeferFrame(c.defers[i])
	}
}

func (c *Codegen) emitDeferFrame(frame deferFrame) {
	for i := len(frame.actions) - 1; i >= 0; i-- {
		c.statement(frame.actions[i].Body)
	}
}
