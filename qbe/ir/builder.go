package ir

import (
	"fmt"
	"strconv"
	"strings"
)

// Builder appends code to a [Function].
//
// It hands out unique temporaries and labels, tracks the current block and
// keeps the IL well formed:
//
//   - emitting before any block was started opens an entry block;
//   - emitting into a terminated block (e.g. code after a return or a
//     break) opens a fresh, unreachable block labelled from Label("dead");
//   - [Builder.StartBlock] after an unterminated block lets control fall
//     through into the new block, as the IL allows.
//
// Names already used by the function's parameters and blocks when the
// builder is created are never handed out again. Temporaries and labels
// chosen by the caller and not obtained from the builder are not tracked.
type Builder struct {
	Fn *Function

	temps  map[string]bool
	labels map[string]bool // reserved label names
	placed map[string]bool // labels of blocks present in Fn
	cur    *Block
}

// NewBuilder returns a builder appending to fn. If fn already has blocks,
// the last one becomes the current block.
func NewBuilder(fn *Function) *Builder {
	b := &Builder{
		Fn:     fn,
		temps:  map[string]bool{},
		labels: map[string]bool{},
		placed: map[string]bool{},
	}
	if fn.Env != nil {
		b.temps[fn.Env.Name] = true
	}
	for _, p := range fn.Params {
		b.temps[p.Name.Name] = true
	}
	for _, blk := range fn.Blocks {
		b.labels[blk.Label] = true
		b.placed[blk.Label] = true
		for _, s := range blk.Stmts {
			if s.Dest != nil {
				b.temps[s.Dest.Name] = true
			}
		}
	}
	if n := len(fn.Blocks); n > 0 {
		b.cur = fn.Blocks[n-1]
	}
	return b
}

// sanitize maps hint to the characters accepted in IL identifiers.
func sanitize(hint, fallback string) string {
	s := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '.':
			return r
		}
		return '_'
	}, hint)
	if s == "" {
		return fallback
	}
	// qbe limits identifiers to 80 bytes; leave room for the ".N" suffix
	if len(s) > 48 {
		s = s[:48]
	}
	return s
}

func unique(used map[string]bool, hint string) string {
	for n := 1; ; n++ {
		name := hint + "." + strconv.Itoa(n)
		if !used[name] {
			used[name] = true
			return name
		}
	}
}

// Temp returns a new temporary named hint.N, unique within the function.
// Characters of hint outside [A-Za-z0-9_.] are replaced by underscores.
func (b *Builder) Temp(hint string) Temp {
	return Temp{Name: unique(b.temps, sanitize(hint, "t"))}
}

// Label returns a new block label named hint.N, unique within the
// function. It does not start a block; see [Builder.StartBlock].
func (b *Builder) Label(hint string) string {
	return unique(b.labels, sanitize(hint, "L"))
}

// StartBlock appends a block named label and makes it current. If the
// previous block is not terminated, control falls through into the new
// one. It panics if the function already has a block with that label.
func (b *Builder) StartBlock(label string) *Block {
	if b.placed[label] {
		panic(fmt.Sprintf("ir: duplicate block @%s in function $%s", label, b.Fn.Name))
	}
	b.labels[label] = true
	b.placed[label] = true
	blk := &Block{Label: label}
	b.Fn.Blocks = append(b.Fn.Blocks, blk)
	b.cur = blk
	return blk
}

// Current returns the current block, or nil if no block was started.
func (b *Builder) Current() *Block { return b.cur }

// Terminated reports whether the current block ends with a jump. Further
// code would go to a fresh unreachable block.
func (b *Builder) Terminated() bool { return b.cur != nil && b.cur.Term != nil }

// block returns the block to emit into, opening one if needed.
func (b *Builder) block() *Block {
	switch {
	case b.cur == nil:
		return b.StartBlock(b.Label("start"))
	case b.cur.Term != nil:
		return b.StartBlock(b.Label("dead"))
	}
	return b.cur
}

func hintFor(in Instr) string {
	switch in := in.(type) {
	case Binary:
		return in.Op.String()
	case Unary:
		return in.Op.String()
	case Compare:
		return "cmp"
	case Load:
		return "load"
	case Alloc:
		return "alloc"
	case Call:
		return "call"
	case VaArg:
		return "vaarg"
	case Phi:
		return "phi"
	}
	return "t"
}

// Emit appends %dest =t in to the current block, with dest a fresh
// temporary, and returns dest.
func (b *Builder) Emit(t Type, in Instr) Temp {
	dest := b.Temp(hintFor(in))
	b.EmitTo(dest, t, in)
	return dest
}

// EmitTo appends dest =t in to the current block. Phi instructions are
// placed after the phis already at the start of the block, as the IL
// requires them to come first.
func (b *Builder) EmitTo(dest Temp, t Type, in Instr) {
	b.temps[dest.Name] = true
	s := Statement{Dest: &dest, Type: t, Instr: in}
	blk := b.block()
	if _, ok := in.(Phi); ok {
		i := 0
		for i < len(blk.Stmts) {
			if _, ok := blk.Stmts[i].Instr.(Phi); !ok {
				break
			}
			i++
		}
		blk.Stmts = append(blk.Stmts, Statement{})
		copy(blk.Stmts[i+1:], blk.Stmts[i:])
		blk.Stmts[i] = s
		return
	}
	blk.Stmts = append(blk.Stmts, s)
}

// Do appends an instruction whose result, if any, is not used (store,
// blit, vastart, a call without result, a comment, ...). A [Terminator]
// passed to Do terminates the current block.
func (b *Builder) Do(in Instr) {
	if t, ok := in.(Terminator); ok {
		b.terminate(t)
		return
	}
	blk := b.block()
	blk.Stmts = append(blk.Stmts, Statement{Instr: in})
}

func (b *Builder) terminate(t Terminator) {
	b.block().Term = t
}

// Jmp terminates the current block with a jump to label.
func (b *Builder) Jmp(label string) { b.terminate(Jmp{Target: label}) }

// Jnz terminates the current block with a jump to then if cond is
// non-zero, to els otherwise.
func (b *Builder) Jnz(cond Value, then, els string) {
	b.terminate(Jnz{Cond: cond, Then: then, Else: els})
}

// Ret terminates the current block with a return of v, or a bare return if
// v is nil.
func (b *Builder) Ret(v Value) { b.terminate(Ret{Value: v}) }

// Hlt terminates the current block with hlt.
func (b *Builder) Hlt() { b.terminate(Hlt{}) }

// Binary emits l op r with type t and returns the result.
func (b *Builder) Binary(t Basic, op BinOp, l, r Value) Temp {
	return b.Emit(t, Binary{Op: op, Left: l, Right: r})
}

// Compare compares l and r, both of type t, and returns the result as a
// word (1 if the comparison holds, 0 otherwise).
func (b *Builder) Compare(t Basic, c Cond, l, r Value) Temp {
	return b.Emit(Word, Compare{Cond: c, Type: t, Left: l, Right: r})
}

// Load loads a value of type t from addr. Sub-word types (which must be
// signed or unsigned, see [Load]) are extended to a word; use Emit with
// [Load] to extend them to a long.
func (b *Builder) Load(t Basic, addr Value) Temp {
	return b.Emit(t.Base(), Load{Type: t, Addr: addr})
}

// Store stores v, of type t, at addr.
func (b *Builder) Store(t Basic, v, addr Value) {
	b.Do(Store{Type: t, Value: v, Addr: addr})
}

// Alloc allocates size bytes on the stack and returns their address (a
// long). The alignment is rounded up to the nearest of 4, 8 or 16; it
// panics for alignments above 16.
func (b *Builder) Alloc(size, align uint64) Temp {
	switch {
	case align <= 4:
		align = 4
	case align <= 8:
		align = 8
	case align <= 16:
		align = 16
	default:
		panic(fmt.Sprintf("ir: stack alignment %d is not supported (max 16)", align))
	}
	return b.Emit(Long, Alloc{Align: align, Size: Int(size)})
}

// Convert applies the unary operation op (an extension, conversion, cast,
// copy or negation) to v and returns the result of type to.
func (b *Builder) Convert(op UnOp, to Basic, v Value) Temp {
	return b.Emit(to, Unary{Op: op, Value: v})
}

// Copy returns a fresh temporary of type t holding v.
func (b *Builder) Copy(t Basic, v Value) Temp {
	return b.Emit(t, Unary{Op: Copy, Value: v})
}

// Call calls callee with args. ret is the return type, nil if the callee
// returns nothing; variadicAt is the index of the ... marker in args or
// [NotVariadic]. The returned bool reports whether a result temporary was
// assigned.
func (b *Builder) Call(ret Type, callee Value, args []Arg, variadicAt int) (Temp, bool) {
	c := Call{Callee: callee, Args: args, VariadicAt: variadicAt}
	if ret == nil {
		b.Do(c)
		return Temp{}, false
	}
	return b.Emit(ret, c), true
}

// Phi returns a temporary of type t holding the value of incoming that
// matches the predecessor block control came from. It is inserted after the
// phis already at the start of the current block.
func (b *Builder) Phi(t Basic, incoming ...PhiArg) Temp {
	return b.Emit(t, Phi{Incoming: incoming})
}

// Blit copies size bytes from src to dst.
func (b *Builder) Blit(src, dst Value, size uint64) {
	b.Do(Blit{Src: src, Dst: dst, Size: size})
}

// VaStart initializes the variable argument list at list.
func (b *Builder) VaStart(list Value) { b.Do(VaStart{List: list}) }

// VaArg fetches the next variadic argument, of type t, from list.
func (b *Builder) VaArg(t Basic, list Value) Temp {
	return b.Emit(t, VaArg{List: list})
}

// Comment appends a comment line to the current block.
func (b *Builder) Comment(text string) { b.Do(Comment{Text: text}) }
