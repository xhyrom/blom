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
		c.ifExpression(node, nil)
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
	c.blockExpression(block, nil)
}

func (c *Codegen) blockExpression(block *ast.Block, hint ast.Type) operand {
	c.scopes.Append()
	defer c.scopes.Pop()
	c.pushDeferFrame()

	for _, statement := range block.Body {
		if c.b.Terminated() {
			break
		}
		c.statement(statement)
	}

	var result operand = void
	if block.Value != nil && !c.b.Terminated() {
		if hint == nil {
			hint = block.Type
		}
		result = c.expr(block.Value, hint)
	}

	frame := c.popDeferFrame()
	if c.b.Terminated() {
		return void
	}
	if len(frame.actions) == 0 || result.typ == nil || result.typ == ast.Void {
		c.emitDeferFrame(frame)
		return result
	}

	// The block's value is computed before its deferred actions run, like a
	// returned value: snapshot it so cleanup can't change it.
	slot := c.slot("block.result", result.typ)
	c.store(result.typ, result.value, slot)
	c.emitDeferFrame(frame)
	return operand{value: c.load(result.typ, slot), typ: result.typ}
}

// condition compiles node to a word that is non-zero when it holds.
func (c *Codegen) condition(node ast.Node) ir.Value {
	return c.convert(c.expr(node, ast.Boolean), ast.Boolean).value
}

// ifExpression lowers both statement and value-producing ifs. resultType is
// nil for statement use, which evaluates and discards the selected branch.
func (c *Codegen) ifExpression(node *ast.If, resultType ast.Type) operand {
	var result ir.Value
	if resultType != nil && resultType != ast.Void {
		result = c.slot("if.result", resultType)
	}

	then := c.b.Label("if.then")
	end := c.b.Label("if.end")

	otherwise := end
	if node.Else != nil {
		otherwise = c.b.Label("if.else")
	}

	c.b.Jnz(c.condition(node.Condition), then, otherwise)

	c.b.StartBlock(then)
	thenValue := c.blockExpression(node.Then, node.Then.Type)
	if result != nil && !c.b.Terminated() {
		converted := c.convert(thenValue, resultType)
		c.store(resultType, converted.value, result)
	}
	c.jumpUnlessTerminated(end)

	if node.Else != nil {
		c.b.StartBlock(otherwise)
		elseValue := c.blockExpression(node.Else, node.Else.Type)
		if result != nil && !c.b.Terminated() {
			converted := c.convert(elseValue, resultType)
			c.store(resultType, converted.value, result)
		}
		c.jumpUnlessTerminated(end)
	}

	c.b.StartBlock(end)
	if result == nil {
		return void
	}
	return operand{value: c.load(resultType, result), typ: resultType}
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
