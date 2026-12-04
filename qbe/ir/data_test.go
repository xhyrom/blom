package ir_test

import (
	"testing"

	"github.com/xhyrom/blom/qbe/ir"
)

func TestDataString(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"", `""`},
		{"hello world", `"hello world"`},
		{"a\"b\\c\n\x00é", `"a\"b\\c\012\000\303\251"`},
		{"tab\there", `"tab\011here"`},
		{"\x7f\xff\r", `"\177\377\015"`},
		{"%d %s ~", `"%d %s ~"`},
	}
	for _, tt := range tests {
		if got := ir.DataString(tt.in).String(); got != tt.want {
			t.Errorf("DataString(%q) = %s, want %s", tt.in, got, tt.want)
		}
	}
}

func TestData(t *testing.T) {
	tests := []struct {
		name string
		data *ir.Data
		want string
	}{
		{
			name: "values",
			data: &ir.Data{Name: "a", Items: []ir.DataItem{
				ir.DataValues{Type: ir.Word, Values: []ir.DataValue{ir.Int(1), ir.Int(2), ir.Int(3)}},
				ir.DataValues{Type: ir.Byte, Values: []ir.DataValue{ir.Int(0)}},
			}},
			want: "data $a = { w 1 2 3, b 0 }",
		},
		{
			name: "zero",
			data: &ir.Data{Name: "b", Items: []ir.DataItem{ir.DataZero{Size: 1000}}},
			want: "data $b = { z 1000 }",
		},
		{
			name: "symbols",
			data: &ir.Data{Name: "c", Items: []ir.DataItem{
				ir.DataValues{Type: ir.Long, Values: []ir.DataValue{ir.Int(-1), ir.DataSymbol{Name: "c"}}},
				ir.DataValues{Type: ir.Long, Values: []ir.DataValue{ir.DataSymbol{Name: "c", Offset: 8}, ir.DataSymbol{Name: "d", Offset: -4}}},
			}},
			want: "data $c = { l -1 $c, l $c + 8, l $d + -4 }",
		},
		{
			name: "symbol followed by values",
			data: &ir.Data{Name: "s", Items: []ir.DataItem{
				ir.DataValues{Type: ir.Long, Values: []ir.DataValue{ir.DataSymbol{Name: "a"}, ir.DataSymbol{Name: "b"}, ir.Int(1), ir.Int(2)}},
				ir.DataValues{Type: ir.Byte, Values: []ir.DataValue{ir.DataSymbol{Name: "a"}, ir.DataString("x"), ir.Int(0)}},
			}},
			want: `data $s = { l $a, l $b, l 1 2, b $a, b "x" 0 }`,
		},
		{
			name: "floats and sub-word types",
			data: &ir.Data{Name: "f", Align: 16, Items: []ir.DataItem{
				ir.DataValues{Type: ir.Double, Values: []ir.DataValue{ir.Float64(1.5)}},
				ir.DataValues{Type: ir.Single, Values: []ir.DataValue{ir.Float32(-0.25)}},
				ir.DataValues{Type: ir.SignedByte, Values: []ir.DataValue{ir.Int(-1)}},
				ir.DataValues{Type: ir.UnsignedHalf, Values: []ir.DataValue{ir.Int(7)}},
			}},
			want: "data $f = align 16 { d d_1.5, s s_-0.25, b -1, h 7 }",
		},
		{
			name: "linkage",
			data: &ir.Data{Linkage: ir.Linkage{Export: true, Thread: true}, Name: "t", Items: []ir.DataItem{ir.DataZero{Size: 4}}},
			want: "export thread data $t = { z 4 }",
		},
		{
			name: "section",
			data: &ir.Data{Linkage: ir.Linkage{Section: ".init_array", Flags: "aw"}, Name: "init", Items: []ir.DataItem{
				ir.DataValues{Type: ir.Long, Values: []ir.DataValue{ir.DataSymbol{Name: "f"}}},
			}},
			want: `section ".init_array" "aw" data $init = { l $f }`,
		},
		{
			name: "empty",
			data: &ir.Data{Name: "e"},
			want: "data $e = { }",
		},
		{
			name: "string",
			data: ir.NewStringData("s", "hi\n", true),
			want: `data $s = { b "hi\012", b 0 }`,
		},
		{
			name: "string without terminator",
			data: ir.NewStringData("s", "hi", false),
			want: `data $s = { b "hi" }`,
		},
		{
			name: "empty string",
			data: ir.NewStringData("s", "", true),
			want: `data $s = { b 0 }`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.data.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDataInvalid(t *testing.T) {
	mustPanic(t, "without values", func() {
		_ = (&ir.Data{Name: "x", Items: []ir.DataItem{ir.DataValues{Type: ir.Word}}}).String()
	})
	mustPanic(t, "flags without a section", func() {
		_ = (&ir.Data{Name: "x", Linkage: ir.Linkage{Flags: "aw"}}).String()
	})
	mustPanic(t, "without a name", func() { _ = (&ir.Data{}).String() })
}
