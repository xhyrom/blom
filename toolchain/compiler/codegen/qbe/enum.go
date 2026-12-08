package qbe

import (
	"blom/ast"
	"blom/tokens"

	"github.com/xhyrom/blom/qbe/ir"
)

// An enum value is a word holding the index of its variant, followed by
// the fields of that variant; all variants share the space after the tag.
// A zeroed enum is its first variant with zeroed fields.

const tagSize = 4

func (c *Codegen) enumLayout(declaration *ast.StructDeclaration, l *layout) {
	payloadAlign := uint64(1)
	for _, variant := range declaration.Variants {
		for _, field := range variant.Fields {
			payloadAlign = max(payloadAlign, c.align(field))
		}
	}

	start := roundUp(tagSize, payloadAlign)
	end := uint64(tagSize)
	for _, variant := range declaration.Variants {
		offsets := make([]uint64, len(variant.Fields))
		at := start
		for i, field := range variant.Fields {
			at = roundUp(at, c.align(field))
			offsets[i] = at
			at += c.size(field)
		}
		l.variants = append(l.variants, offsets)
		end = max(end, at)
	}

	l.align = max(tagSize, payloadAlign)
	l.size = roundUp(end, l.align)

	// QBE only needs the size and alignment: the payload is opaque bytes
	l.aggregate.Alignment = l.align
	l.aggregate.Fields = []ir.Field{{Type: ir.Word}}
	if l.size > tagSize {
		l.aggregate.Fields = append(l.aggregate.Fields, ir.Field{Type: ir.Byte, Count: l.size - tagSize})
	}
}

func isEnum(t ast.Type) bool {
	return isStruct(t) && enumNames[t.(ast.StructType).Key()]
}

// enumNames are the program's enums by key. Set by Generate.
var enumNames map[string]bool

// variant constructs a value of an enum variant.
func (c *Codegen) variant(ref *ast.VariantRef, args []ast.Node) operand {
	l := c.layoutOf(ref.Type)
	fields := c.structs[ref.Type.Key()].Variants[ref.Index].Fields

	address := c.slot("variant", ref.Type)
	c.b.Store(ir.Word, ir.Int(int64(ref.Index)), address)
	for i, arg := range args {
		t := fields[i]
		value := c.convert(c.expr(arg, t), t)
		c.store(t, value.value, c.offset(address, l.variants[ref.Index][i]))
	}

	return operand{value: address, typ: ref.Type}
}

// tag reads the variant index of the enum value at address.
func (c *Codegen) tag(address ir.Value) ir.Value {
	return c.b.Load(ir.Word, address)
}

// match compiles a match: each arm tests its patterns in turn and the first
// that fits binds its names and runs (after its guard).
func (c *Codegen) match(node *ast.Match) operand {
	value := c.expr(node.Value, nil)
	t := value.typ

	// patterns address the value in memory
	address := value.value
	if !isAggregate(t) {
		address = c.slot("match.value", t)
		c.store(t, value.value, address)
	}

	var result ir.Value
	if node.Type != nil && node.Type != ast.Void {
		result = c.slot("match.result", node.Type)
	}

	end := c.b.Label("match.end")

	for i, arm := range node.Arms {
		matched := c.b.Label("match.arm")
		next := c.b.Label("match.next")

		for j, pattern := range arm.Patterns {
			fail := next
			if j < len(arm.Patterns)-1 {
				fail = c.b.Label("match.or")
			}
			c.testPattern(pattern, t, address, fail)
			c.b.Jmp(matched)
			if fail != next {
				c.b.StartBlock(fail)
			}
		}

		c.b.StartBlock(matched)
		c.scopes.Append()
		for _, pattern := range arm.Patterns {
			c.bindPattern(pattern, t, address)
		}

		if arm.Guard != nil {
			body := c.b.Label("match.guarded")
			c.b.Jnz(c.condition(arm.Guard), body, next)
			c.b.StartBlock(body)
		}

		hint := node.Type
		if node.ArmTypes != nil && node.ArmTypes[i] != nil && node.ArmTypes[i] != ast.Void {
			hint = node.ArmTypes[i]
		}

		var armValue operand
		if block, ok := arm.Body.(*ast.Block); ok {
			armValue = c.blockExpression(block, hint)
		} else {
			armValue = c.expr(arm.Body, hint)
		}
		if result != nil && !c.b.Terminated() {
			converted := c.convert(armValue, node.Type)
			c.store(node.Type, converted.value, result)
		}

		c.scopes.Pop()
		c.jumpUnlessTerminated(end)
		c.b.StartBlock(next)
	}

	// the analyzer checked that the arms handle every value
	c.b.Hlt()
	c.b.StartBlock(end)

	if result == nil {
		return void
	}
	return operand{value: c.load(node.Type, result), typ: node.Type}
}

// testPattern jumps to fail unless the value of type t at address fits the
// pattern; otherwise it continues in a new block.
func (c *Codegen) testPattern(pattern *ast.Pattern, t ast.Type, address ir.Value, fail string) {
	var fits ir.Value

	switch pattern.Kind {
	case ast.WildcardPattern:
		return
	case ast.NamePattern:
		if pattern.Binding {
			return
		}
		fits = c.b.Compare(ir.Word, ir.Eq, c.tag(address), ir.Int(int64(pattern.Variant)))
	case ast.VariantPattern:
		fits = c.b.Compare(ir.Word, ir.Eq, c.tag(address), ir.Int(int64(pattern.Variant)))
		c.next(fits, fail)

		l := c.layoutOf(t.(ast.StructType))
		fields := c.structs[t.(ast.StructType).Key()].Variants[pattern.Variant].Fields
		for i, field := range pattern.Fields {
			c.testPattern(field, fields[i], c.offset(address, l.variants[pattern.Variant][i]), fail)
		}
		return
	case ast.LiteralPattern:
		actual := c.load(t, address)
		expected := c.convert(c.expr(pattern.Literal, t), t)
		if t == ast.String {
			fits = c.stringEqual(actual, expected.value)
		} else {
			fits = c.b.Compare(class(t), comparison(tokens.Equals, t), actual, expected.value)
		}
	}

	c.next(fits, fail)
}

// next continues in a new block when fits holds, and jumps to fail
// otherwise.
func (c *Codegen) next(fits ir.Value, fail string) {
	ok := c.b.Label("match.fits")
	c.b.Jnz(fits, ok, fail)
	c.b.StartBlock(ok)
}

// bindPattern declares the names a matching pattern binds, as copies of
// the parts of the value.
func (c *Codegen) bindPattern(pattern *ast.Pattern, t ast.Type, address ir.Value) {
	switch pattern.Kind {
	case ast.NamePattern:
		if pattern.Binding {
			slot := c.local(pattern.Name(), t)
			c.store(t, c.load(t, address), slot)
		}
	case ast.VariantPattern:
		l := c.layoutOf(t.(ast.StructType))
		fields := c.structs[t.(ast.StructType).Key()].Variants[pattern.Variant].Fields
		for i, field := range pattern.Fields {
			c.bindPattern(field, fields[i], c.offset(address, l.variants[pattern.Variant][i]))
		}
	}
}
