package ir_test

import (
	"testing"

	"github.com/xhyrom/blom/qbe/ir"
)

func TestBuilderUniqueNames(t *testing.T) {
	fn := &ir.Function{Name: "f", Params: []ir.Param{{Type: ir.Word, Name: ir.Temp{Name: "x.1"}}}}
	b := ir.NewBuilder(fn)

	seen := map[string]bool{"x.1": true}
	for _, hint := range []string{"x", "x", "x.1", "y", "", "a-b c", "x"} {
		tmp := b.Temp(hint)
		if seen[tmp.Name] {
			t.Errorf("Temp(%q) = %s, already handed out", hint, tmp)
		}
		seen[tmp.Name] = true
	}
	if got := b.Temp("x"); got.Name != "x.5" {
		t.Errorf("Temp(x) = %s, want %%x.5", got)
	}
	if got := b.Temp("a-b c"); got.Name != "a_b_c.2" {
		t.Errorf("sanitized Temp = %s, want %%a_b_c.2", got)
	}
	if got := b.Temp(""); got.Name != "t.2" {
		t.Errorf("Temp(\"\") = %s, want %%t.2", got)
	}

	l1, l2 := b.Label("loop"), b.Label("loop")
	if l1 != "loop.1" || l2 != "loop.2" {
		t.Errorf("labels = %s, %s", l1, l2)
	}
	b.StartBlock("end.1")
	if got := b.Label("end"); got != "end.2" {
		t.Errorf("Label(end) = %s, want end.2 since end.1 is a block", got)
	}
	if got := b.Label("é"); got != "_.1" {
		t.Errorf("Label(é) = %s", got)
	}
	mustPanic(t, "duplicate block @end.1", func() { b.StartBlock("end.1") })
}

func TestBuilderSeedsExistingNames(t *testing.T) {
	fn := &ir.Function{
		Name: "f",
		Env:  &ir.Temp{Name: "env.1"},
		Blocks: []*ir.Block{{
			Label: "start.1",
			Stmts: []ir.Statement{{Dest: &ir.Temp{Name: "add.1"}, Type: ir.Word, Instr: ir.Binary{Op: ir.Add, Left: ir.Int(1), Right: ir.Int(2)}}},
		}},
	}
	b := ir.NewBuilder(fn)
	if b.Current() != fn.Blocks[0] {
		t.Fatal("Current() is not the last existing block")
	}
	if got := b.Temp("env"); got.Name != "env.2" {
		t.Errorf("Temp(env) = %s", got)
	}
	if got := b.Binary(ir.Word, ir.Add, ir.Int(1), ir.Int(1)); got.Name != "add.2" {
		t.Errorf("Binary = %s", got)
	}
	if got := b.Label("start"); got != "start.2" {
		t.Errorf("Label(start) = %s", got)
	}
}

func TestBuilderEmit(t *testing.T) {
	fn := &ir.Function{Name: "f", Return: ir.Word, Params: []ir.Param{{Type: ir.Long, Name: ir.Temp{Name: "p"}}}}
	b := ir.NewBuilder(fn)
	if b.Current() != nil || b.Terminated() {
		t.Fatal("fresh builder has a current block")
	}

	p := ir.Temp{Name: "p"}
	x := b.Load(ir.SignedByte, p) // opens the entry block
	if b.Current() == nil || b.Current().Label != "start.1" {
		t.Fatalf("entry block = %+v", b.Current())
	}
	y := b.Binary(ir.Word, ir.Add, x, ir.Int(1))
	c := b.Compare(ir.Word, ir.Ult, y, ir.Int(10))
	slot := b.Alloc(12, 2)
	b.Store(ir.Word, y, slot)
	d := b.Convert(ir.SWToF, ir.Double, y)
	_ = d
	r, ok := b.Call(ir.Word, ir.Global{Name: "printf"}, []ir.Arg{{Type: ir.Long, Value: ir.Global{Name: "fmt"}}, {Type: ir.Word, Value: y}}, 1)
	if !ok {
		t.Fatal("Call with a return type did not assign")
	}
	if _, ok := b.Call(nil, ir.Global{Name: "g"}, nil, ir.NotVariadic); ok {
		t.Fatal("void Call assigned a result")
	}
	b.EmitTo(ir.Temp{Name: "fixed"}, ir.Word, ir.Unary{Op: ir.Copy, Value: r})
	then, els := b.Label("then"), b.Label("else")
	b.Jnz(c, then, els)
	if !b.Terminated() {
		t.Fatal("Terminated() = false after Jnz")
	}
	b.StartBlock(then)
	b.Ret(ir.Int(1))
	b.StartBlock(els)
	b.Ret(ir.Temp{Name: "fixed"})

	want := `function w $f(l %p) {
@start.1
	%load.1 =w loadsb %p
	%add.1 =w add %load.1, 1
	%cmp.1 =w cultw %add.1, 10
	%alloc.1 =l alloc4 12
	storew %add.1, %alloc.1
	%swtof.1 =d swtof %add.1
	%call.1 =w call $printf(l $fmt, ..., w %add.1)
	call $g()
	%fixed =w copy %call.1
	jnz %cmp.1, @then.1, @else.1
@then.1
	ret 1
@else.1
	ret %fixed
}`
	if got := fn.String(); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestBuilderDeadCode(t *testing.T) {
	fn := &ir.Function{Name: "f"}
	b := ir.NewBuilder(fn)
	b.StartBlock("entry")
	b.Ret(nil)
	b.Comment("after return")      // opens @dead.1
	b.Do(ir.Jmp{Target: "entry2"}) // terminators passed to Do terminate
	b.Store(ir.Word, ir.Int(1), ir.Global{Name: "g"})
	b.Ret(nil)
	b.Ret(nil) // a second return also goes to a dead block

	want := `function $f() {
@entry
	ret
@dead.1
	# after return
	jmp @entry2
@dead.2
	storew 1, $g
	ret
@dead.3
	ret
}`
	if got := fn.String(); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestBuilderImplicitRet(t *testing.T) {
	fn := &ir.Function{Name: "f"}
	b := ir.NewBuilder(fn)
	b.Store(ir.Long, ir.Int(1), ir.Global{Name: "g"})
	b.StartBlock("next") // falls through
	b.Blit(ir.Global{Name: "a"}, ir.Global{Name: "b"}, 8)

	want := "function $f() {\n@start.1\n\tstorel 1, $g\n@next\n\tblit $a, $b, 8\n\tret\n}"
	if got := fn.String(); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if fn.Blocks[1].Term != nil {
		t.Error("String() modified the last block")
	}
}

func TestBuilderPhiFirst(t *testing.T) {
	fn := &ir.Function{Name: "f", Return: ir.Word}
	b := ir.NewBuilder(fn)
	b.StartBlock("start")
	b.Jmp("join")
	b.StartBlock("join")
	b.Comment("join point")
	x := b.Phi(ir.Word, ir.PhiArg{Label: "start", Value: ir.Int(1)})
	sum := b.Binary(ir.Word, ir.Add, x, ir.Int(1))
	y := b.Phi(ir.Long, ir.PhiArg{Label: "start", Value: ir.Int(2)})
	_ = y
	b.Ret(sum)

	want := `function w $f() {
@start
	jmp @join
@join
	%phi.1 =w phi @start 1
	%phi.2 =l phi @start 2
	# join point
	%add.1 =w add %phi.1, 1
	ret %add.1
}`
	if got := fn.String(); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestBuilderAllocAlign(t *testing.T) {
	tests := []struct {
		align uint64
		want  string
	}{
		{0, "alloc4 8"}, {1, "alloc4 8"}, {4, "alloc4 8"}, {5, "alloc8 8"},
		{8, "alloc8 8"}, {9, "alloc16 8"}, {16, "alloc16 8"},
	}
	for _, tt := range tests {
		fn := &ir.Function{Name: "f"}
		ir.NewBuilder(fn).Alloc(8, tt.align)
		if got := fn.Blocks[0].Stmts[0].Instr.String(); got != tt.want {
			t.Errorf("Alloc(8, %d) = %q, want %q", tt.align, got, tt.want)
		}
	}
	mustPanic(t, "not supported", func() { ir.NewBuilder(&ir.Function{Name: "f"}).Alloc(8, 32) })
}

func TestBuilderVariadic(t *testing.T) {
	fn := &ir.Function{Name: "sum", Return: ir.Long, Params: []ir.Param{{Type: ir.Word, Name: ir.Temp{Name: "n"}}}, Variadic: true}
	b := ir.NewBuilder(fn)
	ap := b.Alloc(32, 8)
	b.VaStart(ap)
	v := b.VaArg(ir.Long, ap)
	cp := b.Copy(ir.Long, v)
	b.Ret(cp)
	want := `function l $sum(w %n, ...) {
@start.1
	%alloc.1 =l alloc8 32
	vastart %alloc.1
	%vaarg.1 =l vaarg %alloc.1
	%copy.1 =l copy %vaarg.1
	ret %copy.1
}`
	if got := fn.String(); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
