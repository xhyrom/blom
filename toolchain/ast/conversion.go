package ast

// NumericBits is the number of value bits in an integer representation.
func NumericBits(t Type) uint {
	switch t {
	case Int8, UnsignedInt8, Char:
		return 8
	case Int16, UnsignedInt16:
		return 16
	case Int32, UnsignedInt32:
		return 32
	case Int64, UnsignedInt64:
		return 64
	}
	return 0
}

func IsSignedInteger(t Type) bool {
	return t == Int8 || t == Int16 || t == Int32 || t == Int64
}

// CanWidenNumeric reports whether every value of from is representable in
// to. Signedness and width are considered independently; float conversions
// are allowed only when the source's precision fits the mantissa.
func CanWidenNumeric(from Type, to Type) bool {
	if from == to {
		return true
	}

	if from == Char {
		if to == UnsignedInt8 {
			return true
		}
		if !to.IsInteger() {
			return false
		}
		bits := NumericBits(to)
		if IsSignedInteger(to) {
			return bits > 8
		}
		return bits >= 8
	}

	if !from.IsNumeric() || !to.IsNumeric() {
		return false
	}

	if to == Float32 {
		return from.IsInteger() && NumericBits(from) <= 24
	}
	if to == Float64 {
		return from == Float32 || from.IsInteger() && NumericBits(from) <= 53
	}
	if from.IsFloatingPoint() || to.IsFloatingPoint() {
		return false
	}

	fromBits, toBits := NumericBits(from), NumericBits(to)
	fromSigned, toSigned := IsSignedInteger(from), IsSignedInteger(to)
	if fromSigned == toSigned {
		return toBits > fromBits
	}

	// An unsigned source fits a signed destination only when the
	// destination has an additional sign bit. A signed source can have
	// negative values and therefore never implicitly converts to unsigned.
	return !fromSigned && toSigned && toBits > fromBits
}
