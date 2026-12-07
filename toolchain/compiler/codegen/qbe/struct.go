package qbe

import (
	"blom/ast"
	"blom/compiler/mangling"
	"fmt"
	"strings"

	"github.com/xhyrom/blom/qbe/ir"
)

// layout is the memory layout of a struct (C rules, matching QBE's).
type layout struct {
	aggregate *ir.Aggregate
	offsets   map[string]uint64
	fields    map[string]ast.Type
	size      uint64
	align     uint64
	// variants holds the field offsets of each variant of an enum
	variants [][]uint64
}

func (c *Codegen) layoutOf(t ast.StructType) *layout {
	if l, ok := c.layouts[t.Key()]; ok {
		return l
	}

	declaration, ok := c.structs[t.Key()]
	if !ok {
		panic(fmt.Sprintf("codegen: unknown struct %s (this is a compiler bug)", t))
	}

	l := &layout{
		aggregate: &ir.Aggregate{Name: c.aggregateName(t.Key())},
		offsets:   make(map[string]uint64),
		fields:    make(map[string]ast.Type),
		align:     1,
	}

	if declaration.IsEnum() {
		c.enumLayout(declaration, l)
		c.layouts[t.Key()] = l
		c.module.AddType(l.aggregate)
		return l
	}

	for _, field := range declaration.Fields {
		size, align := c.size(field.Type), c.align(field.Type)

		l.size = roundUp(l.size, align)
		l.offsets[field.Name.Value] = l.size
		l.fields[field.Name.Value] = field.Type
		l.size += size
		l.align = max(l.align, align)

		l.aggregate.Fields = append(l.aggregate.Fields, ir.Field{Type: c.fieldType(field.Type)})
	}

	l.size = roundUp(l.size, l.align)
	if l.size == 0 {
		// an empty struct still needs storage; QBE rejects empty aggregates
		l.size, l.align = 1, 1
		l.aggregate.Fields = []ir.Field{{Type: ir.Byte}}
	}

	c.layouts[t.Key()] = l
	c.module.AddType(l.aggregate)
	return l
}

// fieldType is how a field of type t is described in a QBE aggregate.
func (c *Codegen) fieldType(t ast.Type) ir.Type {
	if s, ok := t.(ast.StructType); ok && !isInterface(t) {
		return c.layoutOf(s).aggregate
	}

	if isFat(t) {
		return c.fatType()
	}

	if array, ok := t.(ast.ArrayType); ok {
		return c.arrayType(array)
	}

	switch memory(t) {
	case ir.SignedByte, ir.UnsignedByte:
		return ir.Byte
	case ir.SignedHalf, ir.UnsignedHalf:
		return ir.Half
	}

	return memory(t)
}

func roundUp(n uint64, to uint64) uint64 {
	return (n + to - 1) / to * to
}

func (c *Codegen) size(t ast.Type) uint64 {
	if s, ok := t.(ast.StructType); ok && !isInterface(t) {
		return c.layoutOf(s).size
	}

	if isFat(t) {
		return 16
	}

	if array, ok := t.(ast.ArrayType); ok {
		return array.Length * c.size(array.Element)
	}

	if t == ast.Void {
		return 1
	}

	return memory(t).Size()
}

func (c *Codegen) align(t ast.Type) uint64 {
	if s, ok := t.(ast.StructType); ok && !isInterface(t) {
		return c.layoutOf(s).align
	}

	if isFat(t) {
		return 8
	}

	if array, ok := t.(ast.ArrayType); ok {
		return c.align(array.Element)
	}

	return c.size(t)
}

// abi is the type used for t in function signatures and calls: small
// integers are passed the way C expects them, structs as QBE aggregates.
func (c *Codegen) abi(t ast.Type) ir.Type {
	if t == ast.Void {
		return nil
	}

	if s, ok := t.(ast.StructType); ok && !isInterface(t) {
		return c.layoutOf(s).aggregate
	}

	if isFat(t) {
		return c.fatType()
	}

	if array, ok := t.(ast.ArrayType); ok {
		return c.arrayType(array)
	}

	return memory(t)
}

// load reads a value of type t from address. A struct "value" is its
// address, so loading one is free; copies happen in store.
func (c *Codegen) load(t ast.Type, address ir.Value) ir.Value {
	if isAggregate(t) {
		return address
	}

	return c.b.Load(memory(t), address)
}

// store writes value (of type t) to address; structs are copied.
func (c *Codegen) store(t ast.Type, value ir.Value, address ir.Value) {
	if isAggregate(t) {
		c.b.Blit(value, address, c.size(t))
		return
	}

	c.b.Store(memory(t), value, address)
}

// zeroFill stores the zero value of t at address.
func (c *Codegen) zeroFill(t ast.Type, address ir.Value) {
	if isFat(t) {
		c.b.Store(ir.Long, ir.Int(0), address)
		c.b.Store(ir.Long, ir.Int(0), c.offset(address, 8))
		return
	}

	if isArray(t) || isEnum(t) {
		c.b.Call(ir.Long, ir.Global{Name: "memset"}, []ir.Arg{
			{Type: ir.Long, Value: address}, {Type: ir.Word, Value: ir.Int(0)}, {Type: ir.Long, Value: ir.Int(int64(c.size(t)))},
		}, ir.NotVariadic)
		return
	}

	s, ok := t.(ast.StructType)
	if !ok {
		c.store(t, zero(t), address)
		return
	}

	l := c.layoutOf(s)
	for _, field := range c.structs[s.Key()].Fields {
		c.zeroFill(field.Type, c.offset(address, l.offsets[field.Name.Value]))
	}
}

func (c *Codegen) offset(address ir.Value, offset uint64) ir.Value {
	if offset == 0 {
		return address
	}

	return c.b.Binary(ir.Long, ir.Add, address, ir.Int(int64(offset)))
}

func (c *Codegen) structLiteral(literal *ast.StructLiteral) operand {
	l := c.layoutOf(literal.Type)
	address := c.slot("literal", literal.Type)

	given := make(map[string]bool, len(literal.Fields))
	for _, field := range literal.Fields {
		given[field.Name.Value] = true
	}

	for _, field := range c.structs[literal.Type.Key()].Fields {
		if !given[field.Name.Value] {
			c.zeroFill(field.Type, c.offset(address, l.offsets[field.Name.Value]))
		}
	}

	for _, field := range literal.Fields {
		t := l.fields[field.Name.Value]
		value := c.convert(c.expr(field.Value, t), t)
		c.store(t, value.value, c.offset(address, l.offsets[field.Name.Value]))
	}

	return operand{value: address, typ: literal.Type}
}

// fieldAddress returns the address of base.member and its type; pointers to
// structs are dereferenced automatically.
func (c *Codegen) fieldAddress(field *ast.Field) (ir.Value, ast.Type) {
	base := c.expr(field.Base, nil)

	structType, ok := base.typ.(ast.StructType)
	if pointer, isPointer := base.typ.(ast.PointerType); isPointer {
		structType, ok = pointer.Inner.(ast.StructType)
	}

	if !ok {
		panic(unsupported(fmt.Sprintf("field access on %s", base.typ), field))
	}

	l := c.layoutOf(structType)
	name := field.Member.(*ast.IdentifierLiteral).Value

	return c.offset(base.value, l.offsets[name]), l.fields[name]
}

// aggregateName turns a struct key (`std.list.List<i32>`) into a QBE type
// name.
func (c *Codegen) aggregateName(key string) string {
	var sb strings.Builder
	for _, r := range key {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_':
			sb.WriteRune(r)
		case r == '*':
			sb.WriteString("_p")
		case r == '<':
			sb.WriteString("_L")
		case r == '>':
			sb.WriteString("_J")
		default:
			sb.WriteRune('_')
		}
	}
	if c.ShortSymbols {
		return mangling.Shorten(sb.String())
	}
	return sb.String()
}
