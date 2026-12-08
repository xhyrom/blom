package qbe

import (
	"blom/ast"

	"github.com/xhyrom/blom/qbe/ir"
)

func (c *Codegen) statement(node ast.Node) {
	switch node := node.(type) {
	case *ast.VariableDeclaration:
		slot := c.local(node.Name.Value, node.Type)

		if node.Init == nil {
			c.zeroFill(node.Type, slot)
			return
		}

		value := c.convert(c.expr(node.Init, node.Type), node.Type)
		c.store(node.Type, value.value, slot)
	case *ast.Block:
		c.block(node)
	case *ast.If:
		c.ifStatement(node)
	case *ast.WhileLoop:
		c.whileLoop(node)
	case *ast.ForIn:
		if node.Lowered != nil {
			c.statement(node.Lowered)
		} else {
			c.forIn(node)
		}
	case *ast.Return:
		c.returnStatement(node)
	case *ast.Defer:
		c.registerDefer(node)
	case *ast.Break:
		target := c.loops[len(c.loops)-1]
		c.emitDefersTo(target.deferDepth)
		c.b.Jmp(target.breakLabel)
	case *ast.Continue:
		target := c.loops[len(c.loops)-1]
		c.emitDefersTo(target.deferDepth)
		c.b.Jmp(target.continueLabel)
	default:
		c.expr(node, nil)
	}
}

func (c *Codegen) block(block *ast.Block) {
	c.scopes.Append()
	defer c.scopes.Pop()
	c.pushDeferFrame()

	for _, statement := range block.Body {
		if c.b.Terminated() {
			break
		}
		c.statement(statement)
	}

	frame := c.popDeferFrame()
	if !c.b.Terminated() {
		c.emitDeferFrame(frame)
	}
}

// condition compiles node to a word that is non-zero when it holds.
func (c *Codegen) condition(node ast.Node) ir.Value {
	return c.convert(c.expr(node, ast.Boolean), ast.Boolean).value
}

func (c *Codegen) ifStatement(node *ast.If) {
	then := c.b.Label("if.then")
	end := c.b.Label("if.end")

	otherwise := end
	if node.Else != nil {
		otherwise = c.b.Label("if.else")
	}

	c.b.Jnz(c.condition(node.Condition), then, otherwise)

	c.b.StartBlock(then)
	c.block(node.Then)
	c.jumpUnlessTerminated(end)

	if node.Else != nil {
		c.b.StartBlock(otherwise)
		c.block(node.Else)
		c.jumpUnlessTerminated(end)
	}

	c.b.StartBlock(end)
}

func (c *Codegen) whileLoop(node *ast.WhileLoop) {
	cond := c.b.Label("loop.cond")
	body := c.b.Label("loop.body")
	end := c.b.Label("loop.end")

	next := cond
	step := ""
	if node.Step != nil {
		step = c.b.Label("loop.step")
		next = step
	}

	c.jumpUnlessTerminated(cond)
	c.b.StartBlock(cond)
	c.b.Jnz(c.condition(node.Condition), body, end)

	c.b.StartBlock(body)
	c.loops = append(c.loops, loop{continueLabel: next, breakLabel: end, deferDepth: len(c.defers)})
	c.block(node.Block)
	c.loops = c.loops[:len(c.loops)-1]

	if node.Step != nil {
		c.jumpUnlessTerminated(step)
		c.b.StartBlock(step)
		c.expr(node.Step, nil)
	}

	c.jumpUnlessTerminated(cond)
	c.b.StartBlock(end)
}

func (c *Codegen) returnStatement(node *ast.Return) {
	if c.b.Terminated() {
		return
	}

	returnType := c.function.Return
	if node.Value == nil && returnType == ast.Void {
		c.emitDefersTo(0)
		c.b.Ret(nil)
		return
	}

	var value ir.Value
	if node.Value == nil {
		value = zero(returnType) // `return;` in main
	} else {
		value = c.convert(c.expr(node.Value, returnType), returnType).value
	}

	slot := c.slot("return", returnType)
	c.store(returnType, value, slot)
	c.emitDefersTo(0)
	c.b.Ret(c.load(returnType, slot))
}

func (c *Codegen) jumpUnlessTerminated(label string) {
	if !c.b.Terminated() {
		c.b.Jmp(label)
	}
}
