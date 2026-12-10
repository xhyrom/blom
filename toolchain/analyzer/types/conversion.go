package types

import (
	"blom/ast"
	"blom/tokens"
	"fmt"
)

// numericBits is the number of value bits in an integer representation.
func numericBits(t ast.Type) uint {
	switch t {
	case ast.Int8, ast.UnsignedInt8, ast.Char:
		return 8
	case ast.Int16, ast.UnsignedInt16:
		return 16
	case ast.Int32, ast.UnsignedInt32:
		return 32
	case ast.Int64, ast.UnsignedInt64:
		return 64
	}
	return 0
}

func isSignedInteger(t ast.Type) bool {
	return t == ast.Int8 || t == ast.Int16 || t == ast.Int32 || t == ast.Int64
}

// canWidenNumeric reports whether every value of from is representable in
// to. Signedness and width are considered independently; float conversions
// are allowed only when the source's precision fits the mantissa.
func canWidenNumeric(from ast.Type, to ast.Type) bool {
	if from == to {
		return true
	}

	if from == ast.Char {
		if to == ast.UnsignedInt8 {
			return true
		}
		if !to.IsInteger() {
			return false
		}
		bits := numericBits(to)
		if isSignedInteger(to) {
			return bits > 8
		}
		return bits >= 8
	}

	if !from.IsNumeric() || !to.IsNumeric() {
		return false
	}

	if to == ast.Float32 {
		return from.IsInteger() && numericBits(from) <= 24
	}
	if to == ast.Float64 {
		return from == ast.Float32 || from.IsInteger() && numericBits(from) <= 53
	}
	if from.IsFloatingPoint() || to.IsFloatingPoint() {
		return false
	}

	fromBits, toBits := numericBits(from), numericBits(to)
	fromSigned, toSigned := isSignedInteger(from), isSignedInteger(to)
	if fromSigned == toSigned {
		return toBits > fromBits
	}

	// An unsigned source fits a signed destination only when the
	// destination has an additional sign bit. A signed source can have
	// negative values and therefore never implicitly converts to unsigned.
	return !fromSigned && toSigned && toBits > fromBits
}

// literalRange returns the exact magnitude and sign of an integer literal
// expression, including the parser's values above i64::max.
func literalRange(node ast.Node) (magnitude uint64, negative bool, ok bool) {
	switch node := node.(type) {
	case *ast.IntLiteral:
		magnitude = node.Magnitude
		if magnitude == 0 && node.Value != 0 {
			magnitude = uint64(node.Value)
		}
		return magnitude, false, true
	case *ast.GroupedExpression:
		return literalRange(node.Expression)
	case *ast.UnaryExpression:
		if node.Operator != tokens.Minus {
			return 0, false, false
		}
		magnitude, negative, ok = literalRange(node.Operand)
		return magnitude, !negative, ok
	}
	return 0, false, false
}

func integerLiteralFits(node ast.Node, to ast.Type) (fits bool, known bool) {
	magnitude, negative, ok := literalRange(node)
	if !ok {
		return false, false
	}

	bits := numericBits(to)
	if bits == 0 {
		return false, false
	}

	if isSignedInteger(to) {
		if negative {
			// i8 accepts -128 through 127, i64 accepts the full
			// -2^63 through 2^63-1 range.
			limit := uint64(1) << (bits - 1)
			return magnitude <= limit, true
		}
		limit := uint64(1)<<(bits-1) - 1
		return magnitude <= limit, true
	}

	if negative {
		return false, true
	}
	if bits == 64 {
		return true, true // every parsed integer literal fits u64
	}
	limit := uint64(1)<<bits - 1
	return magnitude <= limit, true
}

func literalDescription(node ast.Node) string {
	magnitude, negative, ok := literalRange(node)
	if !ok {
		return "this literal"
	}
	if negative {
		return fmt.Sprintf("-%d", magnitude)
	}
	return fmt.Sprintf("%d", magnitude)
}
