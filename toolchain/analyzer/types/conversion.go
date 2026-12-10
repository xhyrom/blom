package types

import (
	"blom/ast"
	"blom/tokens"
	"fmt"
	"math/bits"
)

func numericBits(t ast.Type) uint {
	return ast.NumericBits(t)
}

func isSignedInteger(t ast.Type) bool {
	return ast.IsSignedInteger(t)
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
		if node.Operator == tokens.Plus {
			return literalRange(node.Operand)
		}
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

// integerFloatLiteralFits checks exact integer representation in the
// destination's mantissa, including values above i64::max.
func integerFloatLiteralFits(node ast.Node, to ast.Type) bool {
	magnitude, _, ok := literalRange(node)
	if !ok {
		return false
	}

	precision := 53
	if to == ast.Float32 {
		precision = 24
	}
	if magnitude == 0 || bits.Len64(magnitude) <= precision {
		return true
	}

	// Above the mantissa's width, an integer is exact only when its
	// discarded low bits are all zero.
	return bits.TrailingZeros64(magnitude) >= bits.Len64(magnitude)-precision
}

func literalDescription(node ast.Node) string {
	magnitude, negative, ok := literalRange(node)
	if !ok {
		return "this literal"
	}
	if negative {
		return fmt.Sprintf("-%d", magnitude)
	}
	if unary, ok := node.(*ast.UnaryExpression); ok && unary.Operator == tokens.Plus {
		return "+" + literalDescription(unary.Operand)
	}
	return fmt.Sprintf("%d", magnitude)
}
