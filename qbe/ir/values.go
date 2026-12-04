package ir

import (
	"math"
	"strconv"
)

// Value is an operand of an instruction or jump (a VAL in the IL grammar):
// a [Temp], a [Global] or a constant ([Int], [Float32], [Float64]).
type Value interface {
	String() string
}

// Temp is a function-scope temporary, printed as %name.
type Temp struct {
	Name string
}

func (t Temp) String() string { return "%" + t.Name }

// Global is a global symbol, printed as $name. When Thread is set, the
// symbol is a thread-local one and prints as thread $name (only valid
// inside function bodies).
type Global struct {
	Name   string
	Thread bool
}

func (g Global) String() string {
	if g.Thread {
		return "thread $" + g.Name
	}
	return "$" + g.Name
}

// Int is an integer constant. Constants are untyped 64-bit blobs: only the
// bits required by the context are used.
type Int int64

func (i Int) String() string { return strconv.FormatInt(int64(i), 10) }

// Float32 is a single-precision constant, printed as s_<number>.
//
// Infinities and NaNs have no textual form in the IL; they are emitted as
// the integer constant holding their IEEE 754 bits, which qbe reads the same
// way in single-precision contexts.
type Float32 float32

func (f Float32) String() string {
	v := float32(f)
	if math.IsInf(float64(v), 0) || math.IsNaN(float64(v)) {
		return strconv.FormatUint(uint64(math.Float32bits(v)), 10)
	}
	return "s_" + strconv.FormatFloat(float64(v), 'g', -1, 32)
}

// Float64 is a double-precision constant, printed as d_<number>.
//
// Infinities and NaNs have no textual form in the IL; they are emitted as
// the integer constant holding their IEEE 754 bits, which qbe reads the same
// way in double-precision contexts.
type Float64 float64

func (f Float64) String() string {
	v := float64(f)
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return strconv.FormatInt(int64(math.Float64bits(v)), 10)
	}
	return "d_" + strconv.FormatFloat(v, 'g', -1, 64)
}

// Label is the name of a block. Its String method returns the @name form
// used in jumps and phi instructions.
type Label string

func (l Label) String() string { return "@" + string(l) }
