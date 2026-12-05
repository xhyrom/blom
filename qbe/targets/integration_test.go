package targets_test

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/xhyrom/blom/qbe/ir"
	"github.com/xhyrom/blom/qbe/targets"
)

func g(name string) ir.Global { return ir.Global{Name: name} }

func param(t ir.Type, name string) ir.Param { return ir.Param{Type: t, Name: ir.Temp{Name: name}} }

// buildModule returns a module using every instruction, data item and type
// kind of package ir, together with the output its main function prints.
func buildModule() (*ir.Module, string) {
	m := &ir.Module{}

	pair := m.AddType(&ir.Aggregate{Name: "pair", Fields: []ir.Field{{Type: ir.Long, Count: 2}}})
	mixed := m.AddType(&ir.Aggregate{Name: "mixed", Fields: []ir.Field{{Type: ir.Byte}, {Type: pair}, {Type: ir.Half, Count: 3}}})
	num := m.AddType(&ir.Aggregate{Name: "num", Union: [][]ir.Field{{{Type: ir.Word}}, {{Type: ir.Single}}}})
	valist := m.AddType(&ir.Aggregate{Name: "valist", Alignment: 8, Opaque: 32})
	vec := m.AddType(&ir.Aggregate{Name: "vec", Alignment: 16, Fields: []ir.Field{{Type: ir.Single, Count: 4}}})

	m.AddData(ir.NewStringData("esc", "a\"b\\c\n\x00é", true))
	m.AddData(ir.NewStringData("utf", "žluťoučký\tkůň", true))
	m.AddData(&ir.Data{Name: "zeros", Items: []ir.DataItem{ir.DataZero{Size: 64}}})
	m.AddData(&ir.Data{Name: "table", Align: 8, Items: []ir.DataItem{
		ir.DataValues{Type: ir.Long, Values: []ir.DataValue{ir.DataSymbol{Name: "esc"}, ir.DataSymbol{Name: "zeros", Offset: 8}}},
		ir.DataValues{Type: ir.Word, Values: []ir.DataValue{ir.Int(1), ir.Int(2), ir.Int(3)}},
		ir.DataValues{Type: ir.UnsignedByte, Values: []ir.DataValue{ir.Int(0)}},
		ir.DataZero{Size: 3},
		ir.DataValues{Type: ir.Double, Values: []ir.DataValue{ir.Float64(1.5)}},
		ir.DataValues{Type: ir.Single, Values: []ir.DataValue{ir.Float32(2.5)}},
		ir.DataValues{Type: ir.Half, Values: []ir.DataValue{ir.Int(7)}},
		ir.DataValues{Type: ir.Byte, Values: []ir.DataValue{ir.DataString("xy")}},
	}})
	m.AddData(&ir.Data{Name: "infs", Items: []ir.DataItem{
		ir.DataValues{Type: ir.Double, Values: []ir.DataValue{ir.Float64(math.Inf(-1))}},
		ir.DataValues{Type: ir.Single, Values: []ir.DataValue{ir.Float32(float32(math.Inf(1)))}},
	}})
	m.AddData(&ir.Data{Linkage: ir.Linkage{Thread: true}, Name: "tls", Items: []ir.DataItem{
		ir.DataValues{Type: ir.Word, Values: []ir.DataValue{ir.Int(5)}},
	}})
	m.AddData(&ir.Data{Linkage: ir.Linkage{Export: true}, Name: "blom_exported", Items: []ir.DataItem{
		ir.DataValues{Type: ir.Long, Values: []ir.DataValue{ir.DataSymbol{Name: "table", Offset: -8}}},
	}})

	// l $sum_va(w %n, ...): sums n variadic longs (vastart, vaarg, loop, phi).
	{
		fn := m.AddFunction(&ir.Function{Name: "sum_va", Return: ir.Long, Params: []ir.Param{param(ir.Word, "n")}, Variadic: true})
		b := ir.NewBuilder(fn)
		entry, loop, body, done := b.Label("entry"), b.Label("loop"), b.Label("body"), b.Label("done")
		b.StartBlock(entry)
		ap := b.Alloc(valist.Size(), valist.Align())
		b.VaStart(ap)
		b.Jmp(loop)
		b.StartBlock(loop)
		i, acc, i2, acc2 := b.Temp("i"), b.Temp("acc"), b.Temp("i"), b.Temp("acc")
		b.EmitTo(i, ir.Word, ir.Phi{Incoming: []ir.PhiArg{{Label: entry, Value: ir.Int(0)}, {Label: body, Value: i2}}})
		b.EmitTo(acc, ir.Long, ir.Phi{Incoming: []ir.PhiArg{{Label: entry, Value: ir.Int(0)}, {Label: body, Value: acc2}}})
		b.Jnz(b.Compare(ir.Word, ir.Ult, i, ir.Temp{Name: "n"}), body, done)
		b.StartBlock(body)
		v := b.VaArg(ir.Long, ap)
		b.EmitTo(acc2, ir.Long, ir.Binary{Op: ir.Add, Left: acc, Right: v})
		b.EmitTo(i2, ir.Word, ir.Binary{Op: ir.Add, Left: i, Right: ir.Int(1)})
		b.Jmp(loop)
		b.StartBlock(done)
		b.Ret(acc)
	}

	// :pair $pair_make(l %a, l %b) and l $pair_sum(:pair %p): aggregates.
	{
		fn := m.AddFunction(&ir.Function{Name: "pair_make", Return: pair, Params: []ir.Param{param(ir.Long, "a"), param(ir.Long, "b")}})
		b := ir.NewBuilder(fn)
		mem := b.Alloc(pair.Size(), pair.Align())
		b.Store(ir.Long, ir.Temp{Name: "a"}, mem)
		b.Store(ir.Long, ir.Temp{Name: "b"}, b.Binary(ir.Long, ir.Add, mem, ir.Int(8)))
		b.Ret(mem)

		fn = m.AddFunction(&ir.Function{Name: "pair_sum", Return: ir.Long, Params: []ir.Param{param(pair, "p")}})
		b = ir.NewBuilder(fn)
		x := b.Load(ir.Long, ir.Temp{Name: "p"})
		y := b.Load(ir.Long, b.Binary(ir.Long, ir.Add, ir.Temp{Name: "p"}, ir.Int(8)))
		b.Ret(b.Binary(ir.Long, ir.Add, x, y))
	}

	// w $num_bits(:num %p): union parameter.
	{
		fn := m.AddFunction(&ir.Function{Name: "num_bits", Return: ir.Word, Params: []ir.Param{param(num, "p")}})
		b := ir.NewBuilder(fn)
		b.Ret(b.Load(ir.Word, ir.Temp{Name: "p"}))
	}

	// w $mixed_h(:mixed %p): loads the last half of a padded struct.
	{
		fn := m.AddFunction(&ir.Function{Name: "mixed_h", Return: ir.Word, Params: []ir.Param{param(mixed, "p")}})
		b := ir.NewBuilder(fn)
		b.Ret(b.Load(ir.UnsignedHalf, b.Binary(ir.Long, ir.Add, ir.Temp{Name: "p"}, ir.Int(int64(mixed.Size()-4)))))
	}

	// w $closure(env %e, w %a): environment parameter.
	{
		fn := m.AddFunction(&ir.Function{Name: "closure", Return: ir.Word, Env: &ir.Temp{Name: "e"}, Params: []ir.Param{param(ir.Word, "a")}})
		b := ir.NewBuilder(fn)
		b.Ret(b.Binary(ir.Word, ir.Add, ir.Temp{Name: "e"}, ir.Temp{Name: "a"}))
	}

	// ub $to_byte(w %x) and w $add_byte(w %a, sb %b): sub-word ABI types.
	{
		fn := m.AddFunction(&ir.Function{Name: "to_byte", Return: ir.UnsignedByte, Params: []ir.Param{param(ir.Word, "x")}})
		ir.NewBuilder(fn).Ret(ir.Temp{Name: "x"})

		fn = m.AddFunction(&ir.Function{Name: "add_byte", Return: ir.Word, Params: []ir.Param{param(ir.Word, "a"), param(ir.SignedByte, "b")}})
		b := ir.NewBuilder(fn)
		b.Ret(b.Binary(ir.Word, ir.Add, ir.Temp{Name: "a"}, b.Convert(ir.ExtSB, ir.Word, ir.Temp{Name: "b"})))
	}

	// w $tls_read(): thread-local access.
	{
		fn := m.AddFunction(&ir.Function{Name: "tls_read", Return: ir.Word})
		b := ir.NewBuilder(fn)
		b.Ret(b.Load(ir.Word, ir.Global{Name: "tls", Thread: true}))
	}

	// w $count(w %n): the first block is a jump target (needs a prelude)
	// and %n is reassigned (non-SSA input).
	{
		fn := m.AddFunction(&ir.Function{Name: "count", Return: ir.Word, Params: []ir.Param{param(ir.Word, "n")}})
		b := ir.NewBuilder(fn)
		loop, end := b.Label("loop"), b.Label("end")
		n := ir.Temp{Name: "n"}
		b.StartBlock(loop)
		b.EmitTo(n, ir.Word, ir.Binary{Op: ir.Sub, Left: n, Right: ir.Int(1)})
		b.Jnz(b.Compare(ir.Word, ir.Sgt, n, ir.Int(0)), loop, end)
		b.StartBlock(end)
		b.Ret(n)
	}

	// w $ops(w %x, l %y, s %f, d %g): every operation, comparison,
	// conversion, load, store, alloc and blit.
	{
		fn := m.AddFunction(&ir.Function{
			Name:   "ops",
			Return: ir.Word,
			Params: []ir.Param{param(ir.Word, "x"), param(ir.Long, "y"), param(ir.Single, "f"), param(ir.Double, "g")},
		})
		b := ir.NewBuilder(fn)
		x, y, f, d := ir.Temp{Name: "x"}, ir.Temp{Name: "y"}, ir.Temp{Name: "f"}, ir.Temp{Name: "g"}
		b.Comment("integer arithmetic")
		acc := b.Copy(ir.Word, x)
		for _, op := range []ir.BinOp{ir.Add, ir.Sub, ir.Mul, ir.Div, ir.UDiv, ir.Rem, ir.URem, ir.Or, ir.Xor, ir.And, ir.Sar, ir.Shr, ir.Shl} {
			acc = b.Binary(ir.Word, ir.Xor, acc, b.Binary(ir.Word, op, x, ir.Int(3)))
			acc = b.Binary(ir.Word, ir.Xor, acc, b.Binary(ir.Long, op, y, ir.Int(3)))
		}
		b.Comment("float arithmetic")
		for _, op := range []ir.BinOp{ir.Add, ir.Sub, ir.Mul, ir.Div} {
			b.Binary(ir.Single, op, f, ir.Float32(0.5))
			b.Binary(ir.Double, op, d, ir.Float64(0.25))
		}
		for _, t := range []ir.Basic{ir.Word, ir.Long, ir.Single, ir.Double} {
			b.Convert(ir.Neg, t, map[ir.Basic]ir.Value{ir.Word: x, ir.Long: y, ir.Single: f, ir.Double: d}[t])
		}
		b.Comment("comparisons")
		for _, c := range []ir.Cond{ir.Eq, ir.Ne, ir.Sle, ir.Slt, ir.Sge, ir.Sgt, ir.Ule, ir.Ult, ir.Uge, ir.Ugt} {
			acc = b.Binary(ir.Word, ir.Add, acc, b.Compare(ir.Word, c, x, ir.Int(3)))
			acc = b.Binary(ir.Word, ir.Add, acc, b.Compare(ir.Long, c, y, ir.Int(-3)))
		}
		for _, c := range []ir.Cond{ir.Eq, ir.Ne, ir.Le, ir.Lt, ir.Ge, ir.Gt, ir.O, ir.UO} {
			acc = b.Binary(ir.Word, ir.Add, acc, b.Compare(ir.Single, c, f, ir.Float32(1)))
			acc = b.Binary(ir.Word, ir.Add, acc, b.Compare(ir.Double, c, d, ir.Float64(1)))
		}
		b.EmitTo(b.Temp("cmpl"), ir.Long, ir.Compare{Cond: ir.Ugt, Type: ir.Long, Left: y, Right: ir.Int(0)})
		b.Comment("conversions")
		for _, op := range []ir.UnOp{ir.ExtSW, ir.ExtUW} {
			b.Convert(op, ir.Long, x)
		}
		for _, op := range []ir.UnOp{ir.ExtSH, ir.ExtUH, ir.ExtSB, ir.ExtUB} {
			b.Convert(op, ir.Word, x)
			b.Convert(op, ir.Long, x)
		}
		b.Convert(ir.ExtS, ir.Double, f)
		b.Convert(ir.TruncD, ir.Single, d)
		for _, to := range []ir.Basic{ir.Word, ir.Long} {
			b.Convert(ir.SToSI, to, f)
			b.Convert(ir.SToUI, to, f)
			b.Convert(ir.DToSI, to, d)
			b.Convert(ir.DToUI, to, d)
		}
		for _, to := range []ir.Basic{ir.Single, ir.Double} {
			b.Convert(ir.SWToF, to, x)
			b.Convert(ir.UWToF, to, x)
			b.Convert(ir.SLToF, to, y)
			b.Convert(ir.ULToF, to, y)
		}
		b.Convert(ir.Cast, ir.Single, x)
		b.Convert(ir.Cast, ir.Word, f)
		b.Convert(ir.Cast, ir.Double, y)
		b.Convert(ir.Cast, ir.Long, d)
		b.Copy(ir.Double, ir.Float64(math.Inf(1)))
		b.Copy(ir.Single, ir.Float32(float32(math.NaN())))
		b.Comment("memory")
		mem := b.Alloc(vec.Size(), vec.Align())
		small := b.Emit(ir.Long, ir.Alloc{Align: 4, Size: ir.Int(8)})
		big := b.Emit(ir.Long, ir.Alloc{Align: 8, Size: y})
		_ = big
		for _, st := range []struct {
			t ir.Basic
			v ir.Value
		}{
			{ir.Byte, x}, {ir.SignedByte, x}, {ir.UnsignedByte, x}, {ir.Half, x}, {ir.SignedHalf, x}, {ir.UnsignedHalf, x},
			{ir.Word, x}, {ir.Long, y}, {ir.Single, f}, {ir.Double, d},
		} {
			b.Store(st.t, st.v, mem)
		}
		for _, t := range []ir.Basic{ir.Word, ir.Long, ir.Single, ir.Double, ir.SignedByte, ir.UnsignedByte, ir.SignedHalf, ir.UnsignedHalf} {
			b.Load(t, mem)
		}
		for _, l := range []ir.Load{
			{Type: ir.Word, Addr: mem, Signed: true}, {Type: ir.Word, Addr: mem, Unsigned: true}, {Type: ir.Word, Addr: mem},
			{Type: ir.SignedByte, Addr: mem}, {Type: ir.UnsignedHalf, Addr: mem},
		} {
			b.Emit(ir.Long, l)
		}
		b.Blit(mem, small, 8)
		b.Ret(acc)
	}

	// w $main(w %argc, l %argv): prints results computed by the above.
	var want strings.Builder
	{
		fn := m.AddFunction(&ir.Function{
			Linkage: ir.Linkage{Export: true},
			Name:    "main",
			Return:  ir.Word,
			Params:  []ir.Param{param(ir.Word, "argc"), param(ir.Long, "argv")},
		})
		b := ir.NewBuilder(fn)

		var format []string
		var args []ir.Arg
		out := func(spec string, t ir.Basic, v ir.Value, expect string) {
			format = append(format, spec)
			args = append(args, ir.Arg{Type: t, Value: v})
			want.WriteString(expect + " ")
		}

		// Unreachable unless argc == 12345: exit(3) then hlt.
		weird, normal := b.Label("weird"), b.Label("normal")
		b.Jnz(b.Compare(ir.Word, ir.Eq, ir.Temp{Name: "argc"}, ir.Int(12345)), weird, normal)
		b.StartBlock(weird)
		b.Call(nil, g("exit"), []ir.Arg{{Type: ir.Word, Value: ir.Int(3)}}, ir.NotVariadic)
		b.Hlt()
		b.StartBlock(normal)

		sum, _ := b.Call(ir.Long, g("sum_va"), []ir.Arg{
			{Type: ir.Word, Value: ir.Int(3)}, {Type: ir.Long, Value: ir.Int(10)}, {Type: ir.Long, Value: ir.Int(20)}, {Type: ir.Long, Value: ir.Int(30)},
		}, 1)
		out("%ld", ir.Long, sum, "60")

		pr, _ := b.Call(pair, g("pair_make"), []ir.Arg{{Type: ir.Long, Value: ir.Int(4)}, {Type: ir.Long, Value: ir.Int(5)}}, ir.NotVariadic)
		cp := b.Alloc(pair.Size(), pair.Align())
		b.Blit(pr, cp, pair.Size())
		ps, _ := b.Call(ir.Long, g("pair_sum"), []ir.Arg{{Type: pair, Value: cp}}, ir.NotVariadic)
		out("%ld", ir.Long, ps, "9")

		out("%d", ir.Word, b.Compare(ir.Word, ir.Ult, b.Copy(ir.Word, ir.Int(-1)), ir.Int(1)), "0")
		out("%d", ir.Word, b.Compare(ir.Word, ir.Slt, b.Copy(ir.Word, ir.Int(-1)), ir.Int(1)), "1")
		out("%d", ir.Word, b.Compare(ir.Long, ir.Uge, b.Copy(ir.Long, ir.Int(-1)), ir.Int(1)), "1")
		out("%u", ir.Word, b.Binary(ir.Word, ir.UDiv, b.Copy(ir.Word, ir.Int(-8)), ir.Int(2)), "2147483644")
		out("%d", ir.Word, b.Binary(ir.Word, ir.Div, b.Copy(ir.Word, ir.Int(-8)), ir.Int(2)), "-4")
		out("%d", ir.Word, b.Binary(ir.Word, ir.Shr, b.Copy(ir.Word, ir.Int(-1)), ir.Int(28)), "15")
		out("%d", ir.Word, b.Binary(ir.Word, ir.Sar, b.Copy(ir.Word, ir.Int(-16)), ir.Int(2)), "-4")
		out("%d", ir.Word, b.Binary(ir.Word, ir.URem, b.Copy(ir.Word, ir.Int(-1)), ir.Int(10)), "5")
		out("%d", ir.Word, b.Convert(ir.DToSI, ir.Word, b.Copy(ir.Double, ir.Float64(-2.5))), "-2")
		out("%ld", ir.Long, b.Convert(ir.ExtUW, ir.Long, b.Copy(ir.Word, ir.Int(-1))), "4294967295")
		out("%ld", ir.Long, b.Convert(ir.ExtSW, ir.Long, b.Copy(ir.Word, ir.Int(-1))), "-1")

		tls, _ := b.Call(ir.Word, g("tls_read"), nil, ir.NotVariadic)
		out("%d", ir.Word, tls, "5")

		cl := ir.Call{Callee: g("closure"), Env: ir.Int(7), Args: []ir.Arg{{Type: ir.Word, Value: ir.Int(3)}}, VariadicAt: ir.NotVariadic}
		out("%d", ir.Word, b.Emit(ir.Word, cl), "10")

		by, _ := b.Call(ir.UnsignedByte, g("to_byte"), []ir.Arg{{Type: ir.Word, Value: ir.Int(0x1ff)}}, ir.NotVariadic)
		out("%d", ir.Word, b.Convert(ir.ExtUB, ir.Word, by), "255")
		ab, _ := b.Call(ir.Word, g("add_byte"), []ir.Arg{{Type: ir.Word, Value: ir.Int(10)}, {Type: ir.SignedByte, Value: ir.Int(255)}}, ir.NotVariadic)
		out("%d", ir.Word, ab, "9")

		nm := b.Alloc(num.Size(), num.Align())
		b.Store(ir.Single, ir.Float32(1), nm)
		nb, _ := b.Call(ir.Word, g("num_bits"), []ir.Arg{{Type: num, Value: nm}}, ir.NotVariadic)
		out("%d", ir.Word, nb, "1065353216")

		mx := b.Alloc(mixed.Size(), mixed.Align())
		b.Store(ir.Half, ir.Int(77), b.Binary(ir.Long, ir.Add, mx, ir.Int(int64(mixed.Size()-4))))
		mh, _ := b.Call(ir.Word, g("mixed_h"), []ir.Arg{{Type: mixed, Value: mx}}, ir.NotVariadic)
		out("%d", ir.Word, mh, "77")

		cnt, _ := b.Call(ir.Word, g("count"), []ir.Arg{{Type: ir.Word, Value: ir.Int(5)}}, ir.NotVariadic)
		out("%d", ir.Word, cnt, "0")

		b.Call(ir.Word, g("ops"), []ir.Arg{
			{Type: ir.Word, Value: ir.Int(7)}, {Type: ir.Long, Value: ir.Int(9)},
			{Type: ir.Single, Value: ir.Float32(1.5)}, {Type: ir.Double, Value: ir.Float64(2.5)},
		}, ir.NotVariadic)

		out("%d", ir.Word, b.Load(ir.Word, b.Binary(ir.Long, ir.Add, g("table"), ir.Int(20))), "2")
		out("%d", ir.Word, b.Compare(ir.Long, ir.Eq, b.Load(ir.Long, g("table")), g("esc")), "1")
		zp := b.Load(ir.Long, b.Binary(ir.Long, ir.Add, g("table"), ir.Int(8)))
		out("%d", ir.Word, b.Compare(ir.Long, ir.Eq, zp, b.Binary(ir.Long, ir.Add, g("zeros"), ir.Int(8))), "1")
		out("%ld", ir.Long, b.Load(ir.Long, zp), "0")
		out("%.2f", ir.Double, b.Load(ir.Double, b.Binary(ir.Long, ir.Add, g("table"), ir.Int(32))), "1.50")
		out("%.2f", ir.Double, b.Convert(ir.ExtS, ir.Double, b.Load(ir.Single, b.Binary(ir.Long, ir.Add, g("table"), ir.Int(40)))), "2.50")
		out("%d", ir.Word, b.Load(ir.UnsignedHalf, b.Binary(ir.Long, ir.Add, g("table"), ir.Int(44))), "7")
		out("%c", ir.Word, b.Load(ir.UnsignedByte, b.Binary(ir.Long, ir.Add, g("table"), ir.Int(47))), "y")
		out("%d", ir.Word, b.Compare(ir.Long, ir.Eq, b.Load(ir.Long, g("blom_exported")), b.Binary(ir.Long, ir.Sub, g("table"), ir.Int(8))), "1")

		out("%.2f", ir.Double, b.Binary(ir.Double, ir.Mul, b.Copy(ir.Double, ir.Float64(1.5)), ir.Float64(2)), "3.00")
		out("%.9g", ir.Double, b.Convert(ir.ExtS, ir.Double, b.Copy(ir.Single, ir.Float32(0.1))), "0.100000001")
		out("%f", ir.Double, b.Copy(ir.Double, ir.Float64(math.Inf(1))), "inf")
		out("%f", ir.Double, b.Load(ir.Double, g("infs")), "-inf")
		out("%f", ir.Double, b.Convert(ir.ExtS, ir.Double, b.Load(ir.Single, b.Binary(ir.Long, ir.Add, g("infs"), ir.Int(8)))), "inf")
		out("%d", ir.Word, b.Compare(ir.Double, ir.UO, b.Copy(ir.Double, ir.Float64(math.NaN())), ir.Float64(0)), "1")
		out("%d", ir.Word, b.Compare(ir.Single, ir.Gt, b.Convert(ir.SWToF, ir.Single, b.Copy(ir.Word, ir.Int(-3))), ir.Float32(-4)), "1")
		out("%d", ir.Word, b.Convert(ir.Cast, ir.Word, ir.Float32(1)), "1065353216")

		fmtData := ir.NewStringData("fmt", strings.Join(format, " ")+"\n", true)
		m.AddData(fmtData)
		b.Call(ir.Word, g("printf"), append([]ir.Arg{{Type: ir.Long, Value: g(fmtData.Name)}}, args...), 1)

		strFmt := ir.NewStringData("strfmt", "%s|%s|%s\n", true)
		m.AddData(strFmt)
		b.Call(ir.Word, g("printf"), []ir.Arg{
			{Type: ir.Long, Value: g(strFmt.Name)}, {Type: ir.Long, Value: g("esc")},
			{Type: ir.Long, Value: b.Binary(ir.Long, ir.Add, g("esc"), ir.Int(7))}, {Type: ir.Long, Value: g("utf")},
		}, 1)
		b.Ret(ir.Int(0))
		b.Comment("dead code after return")
		b.Call(nil, g("abort"), nil, ir.NotVariadic)
	}
	got := strings.TrimSuffix(want.String(), " ") + "\n" + "a\"b\\c\n|é|žluťoučký\tkůň\n"
	return m, got
}

func TestCompileModule(t *testing.T) {
	lookQBE(t)
	m, _ := buildModule()
	il := m.String()
	for _, tgt := range targets.All() {
		t.Run(string(tgt), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			asm, err := targets.Compile(ctx, il, tgt)
			if err != nil && strings.Contains(err.Error(), "unknown target") {
				t.Skipf("the installed qbe doesn't support %s", tgt)
			}
			if err != nil {
				t.Fatalf("%v\nIL:\n%s", err, numbered(il))
			}
			if !strings.Contains(asm, "main") {
				t.Errorf("assembly does not define main:\n%s", asm)
			}
		})
	}
}

// TestRunModule assembles and links the module for the host and checks what
// it prints.
func TestRunModule(t *testing.T) {
	lookQBE(t)
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("running native code is only tested on linux and darwin")
	}
	cc, err := exec.LookPath("cc")
	if err != nil {
		t.Skip("cc not found")
	}
	m, want := buildModule()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	asm, err := targets.Compile(ctx, m.String(), targets.Default())
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	src, bin := filepath.Join(dir, "prog.s"), filepath.Join(dir, "prog")
	if err := os.WriteFile(src, []byte(asm), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.CommandContext(ctx, cc, "-o", bin, src).CombinedOutput(); err != nil {
		t.Fatalf("cc: %v\n%s", err, out)
	}
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, bin)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("running program: %v\n%s", err, stderr.String())
	}
	if got := stdout.String(); got != want {
		t.Errorf("program printed\n%q\nwant\n%q", got, want)
	}
}

func numbered(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = fmt.Sprintf("%4d  %s", i+1, l)
	}
	return strings.Join(lines, "\n")
}
