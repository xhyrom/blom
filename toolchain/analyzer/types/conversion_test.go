package types

import (
	"blom/ast"
	"fmt"
	"testing"
)

// TestNumericImplicitConversions pins the range-preserving conversion matrix.
// A regression that admits i32 -> u8, i32 -> u32, i64 -> f64 or u32 -> f32
// fails a hand-written case here.
func TestNumericImplicitConversions(t *testing.T) {
	allowed := map[ast.TypeId][]ast.TypeId{
		ast.Int8:          {ast.Int16, ast.Int32, ast.Int64, ast.Float32, ast.Float64},
		ast.UnsignedInt8:  {ast.UnsignedInt16, ast.UnsignedInt32, ast.UnsignedInt64, ast.Int16, ast.Int32, ast.Int64, ast.Float32, ast.Float64},
		ast.Int16:         {ast.Int32, ast.Int64, ast.Float32, ast.Float64},
		ast.UnsignedInt16: {ast.UnsignedInt32, ast.UnsignedInt64, ast.Int32, ast.Int64, ast.Float32, ast.Float64},
		ast.Int32:         {ast.Int64, ast.Float64},
		ast.UnsignedInt32: {ast.UnsignedInt64, ast.Int64, ast.Float64},
		ast.Int64:         {},
		ast.UnsignedInt64: {},
		ast.Char: {
			ast.UnsignedInt8, ast.UnsignedInt16, ast.UnsignedInt32, ast.UnsignedInt64,
			ast.Int16, ast.Int32, ast.Int64,
		},
		ast.Float32: {ast.Float64},
	}

	types := []ast.TypeId{
		ast.Int8, ast.UnsignedInt8, ast.Int16, ast.UnsignedInt16,
		ast.Int32, ast.UnsignedInt32, ast.Int64, ast.UnsignedInt64, ast.Char,
		ast.Float32, ast.Float64,
	}
	a := &TypeAnalyzer{}
	for _, from := range types {
		for _, to := range types {
			want := from == to
			for _, candidate := range allowed[from] {
				want = want || candidate == to
			}
			t.Run(fmt.Sprintf("%s_to_%s", from, to), func(t *testing.T) {
				if got := a.canBeImplicitlyCast(from, to); got != want {
					t.Fatalf("canBeImplicitlyCast(%s, %s) = %v, want %v", from, to, got, want)
				}
			})
		}
	}

	for _, test := range []struct {
		from ast.TypeId
		to   ast.TypeId
		want bool
	}{
		{ast.Float32, ast.Float32, true},
		{ast.Float32, ast.Float64, true},
		{ast.Float64, ast.Float64, true},
		{ast.Float64, ast.Float32, false},
		{ast.Float32, ast.Int64, false},
		{ast.Float64, ast.Int32, false},
	} {
		t.Run(fmt.Sprintf("%s_to_%s", test.from, test.to), func(t *testing.T) {
			if got := a.canBeImplicitlyCast(test.from, test.to); got != test.want {
				t.Fatalf("canBeImplicitlyCast(%s, %s) = %v, want %v", test.from, test.to, got, test.want)
			}
		})
	}
}
