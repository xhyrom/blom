package ir_test

import (
	"testing"

	"github.com/xhyrom/blom/qbe/ir"
)

func TestFunction(t *testing.T) {
	agg := &ir.Aggregate{Name: "one", Fields: []ir.Field{{Type: ir.Word}}}
	tests := []struct {
		name string
		fn   *ir.Function
		want string
	}{
		{
			name: "hello",
			fn: &ir.Function{
				Linkage: ir.Linkage{Export: true},
				Name:    "main",
				Return:  ir.Word,
				Blocks: []*ir.Block{{
					Label: "start",
					Stmts: []ir.Statement{{
						Dest:  &ir.Temp{Name: "r"},
						Type:  ir.Word,
						Instr: ir.Call{Callee: ir.Global{Name: "puts"}, Args: []ir.Arg{{Type: ir.Long, Value: ir.Global{Name: "str"}}}, VariadicAt: ir.NotVariadic},
					}},
					Term: ir.Ret{Value: ir.Int(0)},
				}},
			},
			want: "export function w $main() {\n" +
				"@start\n" +
				"\t%r =w call $puts(l $str)\n" +
				"\tret 0\n" +
				"}",
		},
		{
			name: "params env variadic",
			fn: &ir.Function{
				Name:     "f",
				Env:      &ir.Temp{Name: "e"},
				Params:   []ir.Param{{Type: ir.Word, Name: ir.Temp{Name: "a"}}, {Type: ir.SignedByte, Name: ir.Temp{Name: "b"}}, {Type: agg, Name: ir.Temp{Name: "c"}}},
				Variadic: true,
				Return:   agg,
				Blocks:   []*ir.Block{{Label: "s", Term: ir.Ret{Value: ir.Temp{Name: "c"}}}},
			},
			want: "function :one $f(env %e, w %a, sb %b, :one %c, ...) {\n@s\n\tret %c\n}",
		},
		{
			name: "fallthrough and implicit ret",
			fn: &ir.Function{
				Name: "f",
				Blocks: []*ir.Block{
					{Label: "a", Stmts: []ir.Statement{{Instr: ir.Comment{Text: "falls through"}}}},
					{Label: "b"},
				},
			},
			want: "function $f() {\n@a\n\t# falls through\n@b\n\tret\n}",
		},
		{
			name: "implicit hlt when returning a value",
			fn: &ir.Function{
				Name:   "f",
				Return: ir.Long,
				Blocks: []*ir.Block{{Label: "a", Term: ir.Ret{Value: ir.Int(1)}}, {Label: "dead.1"}},
			},
			want: "function l $f() {\n@a\n\tret 1\n@dead.1\n\thlt\n}",
		},
		{
			name: "no blocks",
			fn:   &ir.Function{Name: "f"},
			want: "function $f() {\n@start\n\tret\n}",
		},
		{
			name: "jump to first block gets a prelude",
			fn: &ir.Function{
				Name:   "f",
				Params: []ir.Param{{Type: ir.Word, Name: ir.Temp{Name: "n"}}},
				Blocks: []*ir.Block{
					{Label: "prelude", Stmts: []ir.Statement{{Dest: &ir.Temp{Name: "n"}, Type: ir.Word, Instr: ir.Binary{Op: ir.Sub, Left: ir.Temp{Name: "n"}, Right: ir.Int(1)}}},
						Term: ir.Jnz{Cond: ir.Temp{Name: "n"}, Then: "prelude", Else: "end"}},
					{Label: "end", Term: ir.Ret{}},
				},
			},
			want: "function $f(w %n) {\n@prelude.1\n@prelude\n\t%n =w sub %n, 1\n\tjnz %n, @prelude, @end\n@end\n\tret\n}",
		},
		{
			name: "section",
			fn: &ir.Function{
				Linkage: ir.Linkage{Export: true, Section: ".text.hot"},
				Name:    "f",
				Blocks:  []*ir.Block{{Label: "s", Term: ir.Ret{}}},
			},
			want: "export section \".text.hot\" function $f() {\n@s\n\tret\n}",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.fn.String(); got != tt.want {
				t.Errorf("String() =\n%s\nwant\n%s", got, tt.want)
			}
		})
	}
}

func TestFunctionInvalid(t *testing.T) {
	mustPanic(t, "thread linkage", func() {
		_ = (&ir.Function{Name: "f", Linkage: ir.Linkage{Thread: true}}).String()
	})
	mustPanic(t, "cannot be used for a parameter", func() {
		_ = (&ir.Function{Name: "f", Params: []ir.Param{{Type: ir.Half, Name: ir.Temp{Name: "x"}}}}).String()
	})
	mustPanic(t, "cannot be used for a return type", func() {
		_ = (&ir.Function{Name: "f", Return: ir.Byte}).String()
	})
	mustPanic(t, "without a name", func() { _ = (&ir.Function{}).String() })
}

func TestBlockString(t *testing.T) {
	blk := &ir.Block{
		Label: "b",
		Stmts: []ir.Statement{{Instr: ir.Store{Type: ir.Long, Value: ir.Int(1), Addr: ir.Temp{Name: "p"}}}},
		Term:  ir.Jmp{Target: "c"},
	}
	want := "@b\n\tstorel 1, %p\n\tjmp @c\n"
	if got := blk.String(); got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	if !blk.Terminated() {
		t.Error("Terminated() = false")
	}
}

func TestModule(t *testing.T) {
	inner := &ir.Aggregate{Name: "inner", Fields: []ir.Field{{Type: ir.Word}}}
	outer := &ir.Aggregate{Name: "outer", Fields: []ir.Field{{Type: inner, Count: 2}}}
	param := &ir.Aggregate{Name: "param", Fields: []ir.Field{{Type: ir.Long}}}

	var m ir.Module
	if got := m.String(); got != "" {
		t.Errorf("empty module = %q", got)
	}
	m.AddType(outer) // inner is pulled in before outer
	m.AddData(ir.NewStringData("s", "x", true))
	m.AddData(&ir.Data{Name: "z", Items: []ir.DataItem{ir.DataZero{Size: 8}}})
	f := m.AddFunction(&ir.Function{Name: "f", Params: []ir.Param{{Type: param, Name: ir.Temp{Name: "p"}}}})
	m.AddFunction(&ir.Function{Name: "g", Return: ir.Word, Blocks: []*ir.Block{{Label: "s", Term: ir.Ret{Value: ir.Int(0)}}}})

	want := `type :inner = { w }
type :outer = { :inner 2 }
type :param = { l }

data $s = { b "x", b 0 }
data $z = { z 8 }

function $f(:param %p) {
@start
	ret
}

function w $g() {
@s
	ret 0
}
`
	for i := 0; i < 3; i++ { // deterministic
		if got := m.String(); got != want {
			t.Fatalf("String() =\n%s\nwant\n%s", got, want)
		}
	}
	if m.Function("f") != f || m.Function("nope") != nil {
		t.Error("Function lookup failed")
	}
	if m.Type("outer") != outer || m.Type("inner") != nil {
		t.Error("Type lookup failed")
	}

	m.AddType(&ir.Aggregate{Name: "inner", Fields: []ir.Field{{Type: ir.Long}}})
	mustPanic(t, "two different types are named :inner", func() { _ = m.String() })
}
