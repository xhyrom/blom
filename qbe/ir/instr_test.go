package ir_test

import (
	"math"
	"testing"

	"github.com/xhyrom/blom/qbe/ir"
)

func TestValues(t *testing.T) {
	tests := []struct {
		val  ir.Value
		want string
	}{
		{ir.Temp{Name: "x.1"}, "%x.1"},
		{ir.Global{Name: "printf"}, "$printf"},
		{ir.Global{Name: "tls", Thread: true}, "thread $tls"},
		{ir.Int(5), "5"},
		{ir.Int(-5), "-5"},
		{ir.Int(math.MinInt64), "-9223372036854775808"},
		{ir.Float32(1.5), "s_1.5"},
		{ir.Float32(0.1), "s_0.1"},
		{ir.Float32(-2), "s_-2"},
		{ir.Float32(3.4028235e38), "s_3.4028235e+38"},
		{ir.Float64(1.5), "d_1.5"},
		{ir.Float64(0.1), "d_0.1"},
		{ir.Float64(1e300), "d_1e+300"},
		{ir.Float64(5e-324), "d_5e-324"},
		{ir.Float64(math.Copysign(0, -1)), "d_-0"},
		{ir.Float64(math.Inf(1)), "9218868437227405312"},
		{ir.Float64(math.Inf(-1)), "-4503599627370496"},
		{ir.Float32(float32(math.Inf(1))), "2139095040"},
		{ir.Float32(float32(math.Inf(-1))), "4286578688"},
		{ir.Label("loop.1"), "@loop.1"},
	}
	for _, tt := range tests {
		if got := tt.val.String(); got != tt.want {
			t.Errorf("%#v.String() = %q, want %q", tt.val, got, tt.want)
		}
	}
	if got := ir.Float64(math.NaN()).String(); got != "9221120237041090561" {
		t.Errorf("NaN = %q", got)
	}
}

var (
	a = ir.Temp{Name: "a"}
	b = ir.Temp{Name: "b"}
	p = ir.Temp{Name: "p"}
)

func TestInstrString(t *testing.T) {
	agg := &ir.Aggregate{Name: "pair", Fields: []ir.Field{{Type: ir.Long, Count: 2}}}
	tests := []struct {
		name string
		in   ir.Instr
		want string
	}{
		{"add", ir.Binary{Op: ir.Add, Left: a, Right: b}, "add %a, %b"},
		{"sub", ir.Binary{Op: ir.Sub, Left: a, Right: ir.Int(1)}, "sub %a, 1"},
		{"mul", ir.Binary{Op: ir.Mul, Left: a, Right: b}, "mul %a, %b"},
		{"div", ir.Binary{Op: ir.Div, Left: a, Right: b}, "div %a, %b"},
		{"udiv", ir.Binary{Op: ir.UDiv, Left: a, Right: b}, "udiv %a, %b"},
		{"rem", ir.Binary{Op: ir.Rem, Left: a, Right: b}, "rem %a, %b"},
		{"urem", ir.Binary{Op: ir.URem, Left: a, Right: b}, "urem %a, %b"},
		{"or", ir.Binary{Op: ir.Or, Left: a, Right: b}, "or %a, %b"},
		{"xor", ir.Binary{Op: ir.Xor, Left: a, Right: b}, "xor %a, %b"},
		{"and", ir.Binary{Op: ir.And, Left: a, Right: b}, "and %a, %b"},
		{"sar", ir.Binary{Op: ir.Sar, Left: a, Right: ir.Int(3)}, "sar %a, 3"},
		{"shr", ir.Binary{Op: ir.Shr, Left: a, Right: ir.Int(3)}, "shr %a, 3"},
		{"shl", ir.Binary{Op: ir.Shl, Left: a, Right: ir.Int(3)}, "shl %a, 3"},

		{"neg", ir.Unary{Op: ir.Neg, Value: a}, "neg %a"},
		{"copy", ir.Unary{Op: ir.Copy, Value: ir.Int(42)}, "copy 42"},
		{"cast", ir.Unary{Op: ir.Cast, Value: a}, "cast %a"},
		{"extsw", ir.Unary{Op: ir.ExtSW, Value: a}, "extsw %a"},
		{"extuw", ir.Unary{Op: ir.ExtUW, Value: a}, "extuw %a"},
		{"extsh", ir.Unary{Op: ir.ExtSH, Value: a}, "extsh %a"},
		{"extuh", ir.Unary{Op: ir.ExtUH, Value: a}, "extuh %a"},
		{"extsb", ir.Unary{Op: ir.ExtSB, Value: a}, "extsb %a"},
		{"extub", ir.Unary{Op: ir.ExtUB, Value: a}, "extub %a"},
		{"exts", ir.Unary{Op: ir.ExtS, Value: a}, "exts %a"},
		{"truncd", ir.Unary{Op: ir.TruncD, Value: a}, "truncd %a"},
		{"stosi", ir.Unary{Op: ir.SToSI, Value: a}, "stosi %a"},
		{"stoui", ir.Unary{Op: ir.SToUI, Value: a}, "stoui %a"},
		{"dtosi", ir.Unary{Op: ir.DToSI, Value: a}, "dtosi %a"},
		{"dtoui", ir.Unary{Op: ir.DToUI, Value: a}, "dtoui %a"},
		{"swtof", ir.Unary{Op: ir.SWToF, Value: a}, "swtof %a"},
		{"uwtof", ir.Unary{Op: ir.UWToF, Value: a}, "uwtof %a"},
		{"sltof", ir.Unary{Op: ir.SLToF, Value: a}, "sltof %a"},
		{"ultof", ir.Unary{Op: ir.ULToF, Value: a}, "ultof %a"},

		{"ceqw", ir.Compare{Cond: ir.Eq, Type: ir.Word, Left: a, Right: b}, "ceqw %a, %b"},
		{"cnel", ir.Compare{Cond: ir.Ne, Type: ir.Long, Left: a, Right: b}, "cnel %a, %b"},
		{"cslew", ir.Compare{Cond: ir.Sle, Type: ir.Word, Left: a, Right: b}, "cslew %a, %b"},
		{"csltw", ir.Compare{Cond: ir.Slt, Type: ir.Word, Left: a, Right: b}, "csltw %a, %b"},
		{"csgel", ir.Compare{Cond: ir.Sge, Type: ir.Long, Left: a, Right: b}, "csgel %a, %b"},
		{"csgtl", ir.Compare{Cond: ir.Sgt, Type: ir.Long, Left: a, Right: b}, "csgtl %a, %b"},
		{"culew", ir.Compare{Cond: ir.Ule, Type: ir.Word, Left: a, Right: b}, "culew %a, %b"},
		{"cultw", ir.Compare{Cond: ir.Ult, Type: ir.Word, Left: a, Right: b}, "cultw %a, %b"},
		{"cultl", ir.Compare{Cond: ir.Ult, Type: ir.Long, Left: a, Right: b}, "cultl %a, %b"},
		{"cugel", ir.Compare{Cond: ir.Uge, Type: ir.Long, Left: a, Right: b}, "cugel %a, %b"},
		{"cugtw", ir.Compare{Cond: ir.Ugt, Type: ir.Word, Left: a, Right: b}, "cugtw %a, %b"},
		{"ceqd", ir.Compare{Cond: ir.Eq, Type: ir.Double, Left: a, Right: b}, "ceqd %a, %b"},
		{"cnes", ir.Compare{Cond: ir.Ne, Type: ir.Single, Left: a, Right: b}, "cnes %a, %b"},
		{"cled", ir.Compare{Cond: ir.Le, Type: ir.Double, Left: a, Right: b}, "cled %a, %b"},
		{"clts", ir.Compare{Cond: ir.Lt, Type: ir.Single, Left: a, Right: b}, "clts %a, %b"},
		{"cged", ir.Compare{Cond: ir.Ge, Type: ir.Double, Left: a, Right: b}, "cged %a, %b"},
		{"cgtd", ir.Compare{Cond: ir.Gt, Type: ir.Double, Left: a, Right: b}, "cgtd %a, %b"},
		{"cod", ir.Compare{Cond: ir.O, Type: ir.Double, Left: a, Right: b}, "cod %a, %b"},
		{"cuos", ir.Compare{Cond: ir.UO, Type: ir.Single, Left: a, Right: b}, "cuos %a, %b"},

		{"loadw", ir.Load{Type: ir.Word, Addr: p}, "loadw %p"},
		{"loadsw", ir.Load{Type: ir.Word, Addr: p, Signed: true}, "loadsw %p"},
		{"loaduw", ir.Load{Type: ir.Word, Addr: p, Unsigned: true}, "loaduw %p"},
		{"loadl", ir.Load{Type: ir.Long, Addr: p}, "loadl %p"},
		{"loadl ignores sign", ir.Load{Type: ir.Long, Addr: p, Signed: true}, "loadl %p"},
		{"loads", ir.Load{Type: ir.Single, Addr: p}, "loads %p"},
		{"loadd", ir.Load{Type: ir.Double, Addr: p}, "loadd %p"},
		{"loadsb", ir.Load{Type: ir.SignedByte, Addr: p}, "loadsb %p"},
		{"loadub", ir.Load{Type: ir.UnsignedByte, Addr: p}, "loadub %p"},
		{"loadsh", ir.Load{Type: ir.SignedHalf, Addr: p}, "loadsh %p"},
		{"loaduh", ir.Load{Type: ir.UnsignedHalf, Addr: ir.Global{Name: "g"}}, "loaduh $g"},

		{"storeb", ir.Store{Type: ir.Byte, Value: a, Addr: p}, "storeb %a, %p"},
		{"storeb sb", ir.Store{Type: ir.SignedByte, Value: a, Addr: p}, "storeb %a, %p"},
		{"storeb ub", ir.Store{Type: ir.UnsignedByte, Value: a, Addr: p}, "storeb %a, %p"},
		{"storeh", ir.Store{Type: ir.Half, Value: a, Addr: p}, "storeh %a, %p"},
		{"storeh sh", ir.Store{Type: ir.SignedHalf, Value: a, Addr: p}, "storeh %a, %p"},
		{"storeh uh", ir.Store{Type: ir.UnsignedHalf, Value: a, Addr: p}, "storeh %a, %p"},
		{"storew", ir.Store{Type: ir.Word, Value: ir.Int(1), Addr: p}, "storew 1, %p"},
		{"storel", ir.Store{Type: ir.Long, Value: a, Addr: p}, "storel %a, %p"},
		{"stores", ir.Store{Type: ir.Single, Value: ir.Float32(1), Addr: p}, "stores s_1, %p"},
		{"stored", ir.Store{Type: ir.Double, Value: ir.Float64(2.5), Addr: p}, "stored d_2.5, %p"},

		{"alloc4", ir.Alloc{Align: 4, Size: ir.Int(8)}, "alloc4 8"},
		{"alloc8", ir.Alloc{Align: 8, Size: ir.Int(16)}, "alloc8 16"},
		{"alloc16", ir.Alloc{Align: 16, Size: a}, "alloc16 %a"},
		{"blit", ir.Blit{Src: a, Dst: b, Size: 16}, "blit %a, %b, 16"},

		{"call", ir.Call{Callee: ir.Global{Name: "f"}, VariadicAt: ir.NotVariadic}, "call $f()"},
		{"call args", ir.Call{
			Callee:     ir.Global{Name: "f"},
			Args:       []ir.Arg{{Type: ir.Word, Value: a}, {Type: ir.SignedByte, Value: ir.Int(1)}, {Type: agg, Value: p}},
			VariadicAt: ir.NotVariadic,
		}, "call $f(w %a, sb 1, :pair %p)"},
		{"call env variadic", ir.Call{
			Callee:     a,
			Env:        b,
			Args:       []ir.Arg{{Type: ir.Word, Value: a}, {Type: ir.Long, Value: b}},
			VariadicAt: 1,
		}, "call %a(env %b, w %a, ..., l %b)"},
		{"call variadic first", ir.Call{
			Callee:     ir.Global{Name: "f"},
			Args:       []ir.Arg{{Type: ir.Double, Value: ir.Float64(1)}},
			VariadicAt: 0,
		}, "call $f(..., d d_1)"},
		{"call variadic last", ir.Call{
			Callee:     ir.Global{Name: "printf"},
			Args:       []ir.Arg{{Type: ir.Long, Value: ir.Global{Name: "fmt"}}},
			VariadicAt: 1,
		}, "call $printf(l $fmt, ...)"},

		{"vastart", ir.VaStart{List: p}, "vastart %p"},
		{"vaarg", ir.VaArg{List: p}, "vaarg %p"},
		{"phi", ir.Phi{Incoming: []ir.PhiArg{{Label: "a", Value: a}, {Label: "b", Value: ir.Int(1)}}}, "phi @a %a, @b 1"},
		{"comment", ir.Comment{Text: "hello"}, "# hello"},
		{"comment newline", ir.Comment{Text: "one\ntwo\r\nthree"}, "# one two three"},
		{"comment empty", ir.Comment{}, "#"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.in.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestInstrInvalid(t *testing.T) {
	tests := []struct {
		name string
		want string
		f    func() string
	}{
		{"slt double", "not valid for floating-point", ir.Compare{Cond: ir.Slt, Type: ir.Double, Left: a, Right: b}.String},
		{"ult single", "not valid for floating-point", ir.Compare{Cond: ir.Ult, Type: ir.Single, Left: a, Right: b}.String},
		{"lt word", "not valid for integer", ir.Compare{Cond: ir.Lt, Type: ir.Word, Left: a, Right: b}.String},
		{"uo long", "not valid for integer", ir.Compare{Cond: ir.UO, Type: ir.Long, Left: a, Right: b}.String},
		{"compare byte", "base type", ir.Compare{Cond: ir.Eq, Type: ir.Byte, Left: a, Right: b}.String},
		{"load byte", "ambiguous load", ir.Load{Type: ir.Byte, Addr: p}.String},
		{"load half", "ambiguous load", ir.Load{Type: ir.Half, Addr: p}.String},
		{"load signed unsigned", "both signed and unsigned", ir.Load{Type: ir.Word, Addr: p, Signed: true, Unsigned: true}.String},
		{"alloc 2", "alignment 2", ir.Alloc{Align: 2, Size: ir.Int(1)}.String},
		{"call arg byte", "cannot be used for a call argument", ir.Call{Callee: a, Args: []ir.Arg{{Type: ir.Byte, Value: a}}, VariadicAt: -1}.String},
		{"call variadic range", "out of range", ir.Call{Callee: a, VariadicAt: 1}.String},
		{"call variadic negative", "out of range", ir.Call{Callee: a, VariadicAt: -2}.String},
		{"phi empty", "without incoming", ir.Phi{}.String},
		{"missing operand", "missing operand", ir.Binary{Op: ir.Add, Left: a}.String},
		{"invalid op", "invalid binary operation", ir.Binary{Left: a, Right: b}.String},
		{"invalid unop", "invalid unary operation", ir.Unary{Value: a}.String},
		{"invalid cond", "invalid comparison", ir.Compare{Type: ir.Word, Left: a, Right: b}.String},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mustPanic(t, tt.want, func() { _ = tt.f() })
		})
	}
}

func TestTerminators(t *testing.T) {
	tests := []struct {
		term ir.Terminator
		want string
	}{
		{ir.Jmp{Target: "loop"}, "jmp @loop"},
		{ir.Jnz{Cond: a, Then: "yes", Else: "no"}, "jnz %a, @yes, @no"},
		{ir.Ret{}, "ret"},
		{ir.Ret{Value: ir.Int(0)}, "ret 0"},
		{ir.Hlt{}, "hlt"},
	}
	for _, tt := range tests {
		if got := tt.term.String(); got != tt.want {
			t.Errorf("String() = %q, want %q", got, tt.want)
		}
	}
}

func TestStatement(t *testing.T) {
	d := &ir.Temp{Name: "d"}
	agg := &ir.Aggregate{Name: "big", Fields: []ir.Field{{Type: ir.Long, Count: 3}}}
	call := ir.Call{Callee: ir.Global{Name: "f"}, VariadicAt: ir.NotVariadic}
	tests := []struct {
		name string
		s    ir.Statement
		want string
	}{
		{"assign", ir.Statement{Dest: d, Type: ir.Word, Instr: ir.Binary{Op: ir.Add, Left: a, Right: b}}, "%d =w add %a, %b"},
		{"bare", ir.Statement{Instr: ir.Store{Type: ir.Word, Value: ir.Int(1), Addr: p}}, "storew 1, %p"},
		{"sub-word load", ir.Statement{Dest: d, Type: ir.SignedByte, Instr: ir.Load{Type: ir.SignedByte, Addr: p}}, "%d =w loadsb %p"},
		{"long load of byte", ir.Statement{Dest: d, Type: ir.Long, Instr: ir.Load{Type: ir.UnsignedByte, Addr: p}}, "%d =l loadub %p"},
		{"call sub-word", ir.Statement{Dest: d, Type: ir.UnsignedByte, Instr: call}, "%d =ub call $f()"},
		{"call aggregate", ir.Statement{Dest: d, Type: agg, Instr: call}, "%d =:big call $f()"},
		{"call void", ir.Statement{Instr: call}, "call $f()"},
		{"compare long", ir.Statement{Dest: d, Type: ir.Long, Instr: ir.Compare{Cond: ir.Eq, Type: ir.Double, Left: a, Right: b}}, "%d =l ceqd %a, %b"},
		{"phi", ir.Statement{Dest: d, Type: ir.Long, Instr: ir.Phi{Incoming: []ir.PhiArg{{Label: "x", Value: a}}}}, "%d =l phi @x %a"},
		{"vaarg", ir.Statement{Dest: d, Type: ir.Double, Instr: ir.VaArg{List: p}}, "%d =d vaarg %p"},
		{"cast", ir.Statement{Dest: d, Type: ir.Single, Instr: ir.Unary{Op: ir.Cast, Value: a}}, "%d =s cast %a"},
		{"float div", ir.Statement{Dest: d, Type: ir.Double, Instr: ir.Binary{Op: ir.Div, Left: a, Right: b}}, "%d =d div %a, %b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.s.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStatementInvalid(t *testing.T) {
	d := &ir.Temp{Name: "d"}
	agg := &ir.Aggregate{Name: "big", Fields: []ir.Field{{Type: ir.Long, Count: 3}}}
	tests := []struct {
		name string
		want string
		s    ir.Statement
	}{
		{"udiv double", "integer", ir.Statement{Dest: d, Type: ir.Double, Instr: ir.Binary{Op: ir.UDiv, Left: a, Right: b}}},
		{"shl single", "integer", ir.Statement{Dest: d, Type: ir.Single, Instr: ir.Binary{Op: ir.Shl, Left: a, Right: b}}},
		{"extsw word", "needs a l result", ir.Statement{Dest: d, Type: ir.Word, Instr: ir.Unary{Op: ir.ExtSW, Value: a}}},
		{"exts single", "needs a d result", ir.Statement{Dest: d, Type: ir.Single, Instr: ir.Unary{Op: ir.ExtS, Value: a}}},
		{"truncd double", "needs a s result", ir.Statement{Dest: d, Type: ir.Double, Instr: ir.Unary{Op: ir.TruncD, Value: a}}},
		{"dtosi single", "integer", ir.Statement{Dest: d, Type: ir.Single, Instr: ir.Unary{Op: ir.DToSI, Value: a}}},
		{"swtof word", "floating-point", ir.Statement{Dest: d, Type: ir.Word, Instr: ir.Unary{Op: ir.SWToF, Value: a}}},
		{"compare float result", "integer", ir.Statement{Dest: d, Type: ir.Double, Instr: ir.Compare{Cond: ir.Eq, Type: ir.Word, Left: a, Right: b}}},
		{"loadd word", "needs a d result", ir.Statement{Dest: d, Type: ir.Word, Instr: ir.Load{Type: ir.Double, Addr: p}}},
		{"loadsb double", "integer", ir.Statement{Dest: d, Type: ir.Double, Instr: ir.Load{Type: ir.SignedByte, Addr: p}}},
		{"alloc word", "needs a l result", ir.Statement{Dest: d, Type: ir.Word, Instr: ir.Alloc{Align: 8, Size: ir.Int(8)}}},
		{"aggregate temp", "basic type", ir.Statement{Dest: d, Type: agg, Instr: ir.Unary{Op: ir.Copy, Value: a}}},
		{"call byte result", "call result", ir.Statement{Dest: d, Type: ir.Byte, Instr: ir.Call{Callee: a, VariadicAt: -1}}},
		{"store assigned", "no result", ir.Statement{Dest: d, Type: ir.Word, Instr: ir.Store{Type: ir.Word, Value: a, Addr: p}}},
		{"add unassigned", "must be assigned", ir.Statement{Instr: ir.Binary{Op: ir.Add, Left: a, Right: b}}},
		{"no instr", "without an instruction", ir.Statement{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mustPanic(t, tt.want, func() { _ = tt.s.String() })
		})
	}
}
