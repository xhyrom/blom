package ir_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/xhyrom/blom/qbe/ir"
)

// mustPanic fails the test unless f panics with a message containing want.
func mustPanic(t *testing.T, want string, f func()) {
	t.Helper()
	defer func() {
		t.Helper()
		r := recover()
		if r == nil {
			t.Fatalf("expected a panic containing %q", want)
		}
		if msg := fmt.Sprint(r); !strings.Contains(msg, want) {
			t.Fatalf("panic %q does not contain %q", msg, want)
		}
	}()
	f()
}

func TestBasic(t *testing.T) {
	tests := []struct {
		typ     ir.Basic
		str     string
		size    uint64
		base    ir.Basic
		integer bool
		float   bool
		isBase  bool
		subWord bool
	}{
		{ir.Word, "w", 4, ir.Word, true, false, true, false},
		{ir.Long, "l", 8, ir.Long, true, false, true, false},
		{ir.Single, "s", 4, ir.Single, false, true, true, false},
		{ir.Double, "d", 8, ir.Double, false, true, true, false},
		{ir.Byte, "b", 1, ir.Word, true, false, false, false},
		{ir.Half, "h", 2, ir.Word, true, false, false, false},
		{ir.SignedByte, "sb", 1, ir.Word, true, false, false, true},
		{ir.UnsignedByte, "ub", 1, ir.Word, true, false, false, true},
		{ir.SignedHalf, "sh", 2, ir.Word, true, false, false, true},
		{ir.UnsignedHalf, "uh", 2, ir.Word, true, false, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.str, func(t *testing.T) {
			if got := tt.typ.String(); got != tt.str {
				t.Errorf("String() = %q, want %q", got, tt.str)
			}
			if got := tt.typ.Size(); got != tt.size {
				t.Errorf("Size() = %d, want %d", got, tt.size)
			}
			if got := tt.typ.Align(); got != tt.size {
				t.Errorf("Align() = %d, want %d", got, tt.size)
			}
			if got := tt.typ.Base(); got != tt.base {
				t.Errorf("Base() = %v, want %v", got, tt.base)
			}
			if got := tt.typ.IsInteger(); got != tt.integer {
				t.Errorf("IsInteger() = %v", got)
			}
			if got := tt.typ.IsFloat(); got != tt.float {
				t.Errorf("IsFloat() = %v", got)
			}
			if got := tt.typ.IsBase(); got != tt.isBase {
				t.Errorf("IsBase() = %v", got)
			}
			if got := tt.typ.IsSubWord(); got != tt.subWord {
				t.Errorf("IsSubWord() = %v", got)
			}
		})
	}
	mustPanic(t, "invalid basic type", func() { _ = ir.Basic(0).String() })
}

func TestAggregateLayout(t *testing.T) {
	inner := &ir.Aggregate{Name: "inner", Fields: []ir.Field{{Type: ir.Byte}, {Type: ir.Long}}}
	tests := []struct {
		name  string
		agg   *ir.Aggregate
		def   string
		size  uint64
		align uint64
	}{
		{
			name: "padding", agg: inner,
			def:  "type :inner = { b, l }",
			size: 16, align: 8,
		},
		{
			name: "array",
			agg:  &ir.Aggregate{Name: "arr", Fields: []ir.Field{{Type: ir.Word}, {Type: ir.Byte, Count: 3}}},
			def:  "type :arr = { w, b 3 }",
			size: 8, align: 4,
		},
		{
			name: "count one",
			agg:  &ir.Aggregate{Name: "one", Fields: []ir.Field{{Type: ir.Half, Count: 1}, {Type: ir.Single, Count: 2}}},
			def:  "type :one = { h, s 2 }",
			size: 12, align: 4,
		},
		{
			name: "explicit align",
			agg:  &ir.Aggregate{Name: "vec", Alignment: 16, Fields: []ir.Field{{Type: ir.Word, Count: 4}}},
			def:  "type :vec = align 16 { w 4 }",
			size: 16, align: 16,
		},
		{
			name: "explicit align below natural",
			agg:  &ir.Aggregate{Name: "low", Alignment: 2, Fields: []ir.Field{{Type: ir.Long}, {Type: ir.Byte}}},
			def:  "type :low = align 2 { l, b }",
			size: 16, align: 8,
		},
		{
			name: "nested",
			agg:  &ir.Aggregate{Name: "outer", Fields: []ir.Field{{Type: ir.Byte}, {Type: inner, Count: 2}, {Type: ir.Half}}},
			def:  "type :outer = { b, :inner 2, h }",
			size: 48, align: 8,
		},
		{
			name: "sub-word fields",
			agg:  &ir.Aggregate{Name: "sub", Fields: []ir.Field{{Type: ir.SignedByte}, {Type: ir.UnsignedHalf}}},
			def:  "type :sub = { b, h }",
			size: 4, align: 2,
		},
		{
			name: "opaque",
			agg:  &ir.Aggregate{Name: "opaque", Alignment: 16, Opaque: 32},
			def:  "type :opaque = align 16 { 32 }",
			size: 32, align: 16,
		},
		{
			name: "opaque size kept",
			agg:  &ir.Aggregate{Name: "odd", Alignment: 8, Opaque: 12},
			def:  "type :odd = align 8 { 12 }",
			size: 12, align: 8,
		},
		{
			name: "union",
			agg:  &ir.Aggregate{Name: "un9", Union: [][]ir.Field{{{Type: ir.Byte}}, {{Type: ir.Single}}}},
			def:  "type :un9 = { { b } { s } }",
			size: 4, align: 4,
		},
		{
			name: "union rounding",
			agg:  &ir.Aggregate{Name: "un", Union: [][]ir.Field{{{Type: ir.Byte, Count: 9}}, {{Type: ir.Long}}}},
			def:  "type :un = { { b 9 } { l } }",
			size: 16, align: 8,
		},
		{
			name: "empty",
			agg:  &ir.Aggregate{Name: "empty"},
			def:  "type :empty = { }",
			size: 0, align: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.agg.Definition(); got != tt.def {
				t.Errorf("Definition() = %q, want %q", got, tt.def)
			}
			if got := tt.agg.Size(); got != tt.size {
				t.Errorf("Size() = %d, want %d", got, tt.size)
			}
			if got := tt.agg.Align(); got != tt.align {
				t.Errorf("Align() = %d, want %d", got, tt.align)
			}
			if got := tt.agg.String(); got != ":"+tt.agg.Name {
				t.Errorf("String() = %q", got)
			}
		})
	}
}

func TestAggregateInvalid(t *testing.T) {
	mustPanic(t, "needs an explicit alignment", func() {
		(&ir.Aggregate{Name: "o", Opaque: 8}).Definition()
	})
	mustPanic(t, "not a power of two", func() {
		(&ir.Aggregate{Name: "a", Alignment: 12, Fields: []ir.Field{{Type: ir.Word}}}).Size()
	})
	mustPanic(t, "cannot have fields", func() {
		(&ir.Aggregate{Name: "o", Alignment: 8, Opaque: 8, Fields: []ir.Field{{Type: ir.Word}}}).Definition()
	})
	mustPanic(t, "cannot also have fields", func() {
		(&ir.Aggregate{Name: "u", Fields: []ir.Field{{Type: ir.Word}}, Union: [][]ir.Field{{{Type: ir.Word}}}}).Definition()
	})
}
