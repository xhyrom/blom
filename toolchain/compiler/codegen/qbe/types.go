package qbe

import (
	"blom/ast"
	"fmt"

	"github.com/xhyrom/blom/qbe/ir"
)

// operand is a compiled expression: an IL value together with its Blom type.
// Keeping the source type around (not just the IL class) is what lets codegen
// pick signed or unsigned instructions and wrap small integers.
type operand struct {
	value ir.Value
	typ   ast.Type
}

// class is the QBE base type a value of t lives in.
func class(t ast.Type) ir.Basic {
	switch t {
	case ast.Int64, ast.UnsignedInt64, ast.String, ast.CString:
		return ir.Long
	case ast.Float32:
		return ir.Single
	case ast.Float64:
		return ir.Double
	}

	// structs are handled by address, like QBE aggregates
	if t.IsPointer() || t.IsFunction() || isAggregate(t) {
		return ir.Long
	}

	return ir.Word
}

// memory is the type used to load and store a value of t.
func memory(t ast.Type) ir.Basic {
	switch t {
	case ast.Int8:
		return ir.SignedByte
	case ast.UnsignedInt8, ast.Char, ast.Boolean:
		return ir.UnsignedByte
	case ast.Int16:
		return ir.SignedHalf
	case ast.UnsignedInt16:
		return ir.UnsignedHalf
	}

	return class(t)
}

func isSigned(t ast.Type) bool {
	switch t {
	case ast.Int8, ast.Int16, ast.Int32, ast.Int64:
		return true
	}

	return false
}

// isInteger reports whether t is an integer-like scalar. (ast pointer types
// answer IsInteger for their pointee, so they are excluded explicitly.)
func isInteger(t ast.Type) bool {
	return !t.IsPointer() && (t.IsInteger() || t == ast.Char || t == ast.Boolean)
}

func isFloat(t ast.Type) bool {
	return t == ast.Float32 || t == ast.Float64
}

func isAddress(t ast.Type) bool {
	return t.IsPointer() || t == ast.CString || t.IsFunction()
}

func isStruct(t ast.Type) bool {
	_, ok := t.(ast.StructType)
	return ok && !isInterface(t)
}

// interfaceNames are the program's interfaces; their values are
// {data, vtable} pairs. Set by Generate (the compiler is single threaded).
var interfaceNames map[string]bool

func isInterface(t ast.Type) bool {
	named, ok := t.(ast.StructType)
	return ok && interfaceNames[named.Name]
}

// isFat reports whether t is a pair of words: {pointer, length} for strings
// and slices, {data, vtable} for interface values.
func isFat(t ast.Type) bool {
	_, slice := t.(ast.SliceType)
	return t == ast.String || slice || isInterface(t)
}

func isArray(t ast.Type) bool {
	_, ok := t.(ast.ArrayType)
	return ok
}

// isAggregate reports whether values of t live in memory and are handled by
// address (structs and fat pointers).
func isAggregate(t ast.Type) bool {
	return isStruct(t) || isFat(t) || isArray(t)
}

// rank orders numeric types for the usual arithmetic conversions.
func rank(t ast.Type) int {
	switch t {
	case ast.Float64:
		return 6
	case ast.Float32:
		return 5
	case ast.Int64, ast.UnsignedInt64:
		return 4
	case ast.Int32, ast.UnsignedInt32:
		return 3
	case ast.Int16, ast.UnsignedInt16:
		return 2
	case ast.Int8, ast.UnsignedInt8, ast.Char:
		return 1
	}

	return 0
}

// common is the type both operands of a binary operator convert to. It
// follows the one legal widening direction selected by the analyzer.
func common(a ast.Type, b ast.Type) ast.Type {
	if a.Equal(b) {
		return a
	}
	if isAddress(a) {
		return a
	}
	if isAddress(b) {
		return b
	}
	if ast.CanWidenNumeric(a, b) {
		return b
	}
	if ast.CanWidenNumeric(b, a) {
		return a
	}

	panic(fmt.Sprintf("codegen: incompatible operand types %s and %s (this is a compiler bug)", a, b))
}

// convert turns op into a value of type to.
func (c *Codegen) convert(op operand, to ast.Type) operand {
	from := op.typ
	if from.Equal(to) {
		return op
	}

	// strings and byte slices share a representation
	if isFat(from) && isFat(to) {
		return operand{value: op.value, typ: to}
	}

	// a pointer to a struct as an interface value
	if isInterface(to) && from.IsPointer() {
		return c.makeFat(op.value, c.vtable(to.(ast.StructType), from.(ast.PointerType).Inner.(ast.StructType)), to)
	}

	// an array viewed as a slice
	if array, ok := from.(ast.ArrayType); ok && isFat(to) {
		return c.makeFat(op.value, ir.Int(int64(array.Length)), to)
	}

	result := func(v ir.Value) operand { return operand{value: v, typ: to} }

	// addresses and pointers share one representation
	if isAddress(from) && isAddress(to) {
		return result(op.value)
	}

	switch {
	case isFloat(from) && isFloat(to):
		if to == ast.Float64 {
			return result(c.b.Convert(ir.ExtS, ir.Double, op.value))
		}
		return result(c.b.Convert(ir.TruncD, ir.Single, op.value))

	case isFloat(from):
		var conversion ir.UnOp
		switch {
		case from == ast.Float32 && isSigned(to):
			conversion = ir.SToSI
		case from == ast.Float32:
			conversion = ir.SToUI
		case isSigned(to):
			conversion = ir.DToSI
		default:
			conversion = ir.DToUI
		}

		target := to
		if isAddress(to) {
			target = ast.Int64
		}

		value := c.b.Convert(conversion, class(target), op.value)
		return c.normalize(operand{value: value, typ: to})

	case isFloat(to):
		var conversion ir.UnOp
		switch {
		case class(from) == ir.Long && isSigned(from):
			conversion = ir.SLToF
		case class(from) == ir.Long:
			conversion = ir.ULToF
		case isSigned(from):
			conversion = ir.SWToF
		default:
			conversion = ir.UWToF
		}

		return result(c.b.Convert(conversion, class(to), op.value))
	}

	// integers, booleans and addresses
	fromClass, toClass := class(from), class(to)

	if to == ast.Boolean {
		return result(c.b.Compare(fromClass, ir.Ne, op.value, ir.Int(0)))
	}

	value := op.value
	switch {
	case fromClass == ir.Word && toClass == ir.Long:
		if isSigned(from) {
			value = c.b.Convert(ir.ExtSW, ir.Long, value)
		} else {
			value = c.b.Convert(ir.ExtUW, ir.Long, value)
		}
	case fromClass == ir.Long && toClass == ir.Word:
		value = c.b.Convert(ir.Copy, ir.Word, value)
	}

	return c.normalize(operand{value: value, typ: to})
}

// normalize wraps a word holding a sub-word integer into its range, so i8
// arithmetic overflows like it would in memory.
func (c *Codegen) normalize(op operand) operand {
	var extension ir.UnOp

	switch op.typ {
	case ast.Int8:
		extension = ir.ExtSB
	case ast.UnsignedInt8, ast.Char:
		extension = ir.ExtUB
	case ast.Int16:
		extension = ir.ExtSH
	case ast.UnsignedInt16:
		extension = ir.ExtUH
	default:
		return op
	}

	if constant, ok := op.value.(ir.Int); ok {
		return operand{value: ir.Int(wrap(int64(constant), op.typ)), typ: op.typ}
	}

	return operand{value: c.b.Convert(extension, ir.Word, op.value), typ: op.typ}
}

// zero is the zero constant of t.
func zero(t ast.Type) ir.Value {
	switch t {
	case ast.Float32:
		return ir.Float32(0)
	case ast.Float64:
		return ir.Float64(0)
	}

	return ir.Int(0)
}

// constant builds a numeric constant of type t.
func constant(value float64, t ast.Type) ir.Value {
	switch t {
	case ast.Float32:
		return ir.Float32(float32(value))
	case ast.Float64:
		return ir.Float64(value)
	}

	return ir.Int(int64(value))
}

func unsupported(what string, node ast.Node) string {
	return fmt.Sprintf("codegen: unsupported %s at %s (this is a compiler bug)", what, node.Location())
}
