package ir

import (
	"fmt"
	"strconv"
	"strings"
)

// Terminator is the jump ending a [Block]: [Jmp], [Jnz], [Ret] or [Hlt].
type Terminator interface {
	String() string
	terminator()
}

// Jmp jumps unconditionally to block Target.
type Jmp struct {
	Target string
}

func (j Jmp) String() string { return "jmp " + Label(j.Target).String() }
func (Jmp) terminator()      {}

// Jnz jumps to block Then if the word Cond is non-zero, to Else otherwise.
type Jnz struct {
	Cond       Value
	Then, Else string
}

func (j Jnz) String() string {
	needValue(j.Cond, "jnz")
	return fmt.Sprintf("jnz %s, %s, %s", j.Cond, Label(j.Then), Label(j.Else))
}
func (Jnz) terminator() {}

// Ret returns from the function, with Value unless it is nil.
type Ret struct {
	Value Value
}

func (r Ret) String() string {
	if r.Value == nil {
		return "ret"
	}
	return "ret " + r.Value.String()
}
func (Ret) terminator() {}

// Hlt terminates the program with a target-dependent error. It marks code
// that is never reached, e.g. after a call to exit().
type Hlt struct{}

func (Hlt) String() string { return "hlt" }
func (Hlt) terminator()    {}

// Statement is one instruction of a block: either an assignment
// (%dest =type instr) when Dest is set, or a bare instruction.
//
// Temporaries only have base types, so the assigned type is printed as
// Type's base type ([Basic.Base]); e.g. a sub-word [Load] into Type
// [SignedByte] assigns a word. [Call] results are the exception: the IL
// accepts sub-word and aggregate return types there, and they are printed
// as given.
type Statement struct {
	Dest  *Temp
	Type  Type
	Instr Instr
}

func (s Statement) String() string {
	if s.Instr == nil {
		panic("ir: statement without an instruction")
	}
	in, isChecked := s.Instr.(checked)
	kind := resultRequired
	if isChecked {
		kind = in.result()
	}
	if s.Dest == nil {
		if isChecked && kind == resultRequired {
			panic(fmt.Sprintf("ir: result of %q must be assigned", s.Instr))
		}
		return s.Instr.String()
	}
	if kind == resultNone {
		panic(fmt.Sprintf("ir: %q has no result to assign", s.Instr))
	}
	var t string
	if _, ok := s.Instr.(Call); ok {
		t = abiType(s.Type, "a call result")
	} else {
		b, ok := s.Type.(Basic)
		if !ok {
			panic(fmt.Sprintf("ir: temporary %s must have a basic type, got %v", s.Dest, s.Type))
		}
		b = b.Base()
		if isChecked {
			in.checkResult(b)
		}
		t = b.String()
	}
	return fmt.Sprintf("%s =%s %s", s.Dest, t, s.Instr)
}

// Block is a basic block: a label, straight-line statements and a
// terminator. A nil Term makes control fall through to the next block of the
// function (see [Function.String] for the last block).
type Block struct {
	Label string
	Stmts []Statement
	Term  Terminator
}

// Terminated reports whether the block ends with a jump.
func (b *Block) Terminated() bool { return b.Term != nil }

func (b *Block) write(sb *strings.Builder) {
	sb.WriteString(Label(b.Label).String())
	sb.WriteByte('\n')
	for _, s := range b.Stmts {
		sb.WriteByte('\t')
		sb.WriteString(s.String())
		sb.WriteByte('\n')
	}
	if b.Term != nil {
		sb.WriteByte('\t')
		sb.WriteString(b.Term.String())
		sb.WriteByte('\n')
	}
}

func (b *Block) String() string {
	var sb strings.Builder
	b.write(&sb)
	return sb.String()
}

// Linkage holds the linkage flags of a function or data definition.
type Linkage struct {
	Export bool
	// Thread places data in thread-local storage. Not valid for functions.
	Thread bool
	// Section, when not empty, is the section the definition goes to, with
	// optional section Flags (which require Section).
	Section string
	Flags   string
}

func (l Linkage) String() string {
	var parts []string
	if l.Export {
		parts = append(parts, "export")
	}
	if l.Thread {
		parts = append(parts, "thread")
	}
	if l.Section != "" {
		parts = append(parts, "section "+quote(l.Section))
		if l.Flags != "" {
			parts = append(parts, quote(l.Flags))
		}
	} else if l.Flags != "" {
		panic("ir: section flags without a section")
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, " ") + " "
}

// Param is a function parameter. Type is a base type, a sub-word type or
// an aggregate (in which case the parameter holds a pointer to it).
type Param struct {
	Type Type
	Name Temp
}

func (p Param) String() string {
	return abiType(p.Type, "a parameter") + " " + p.Name.String()
}

// Function is a function definition.
type Function struct {
	Linkage Linkage
	Name    string
	Env     *Temp // environment parameter, nil for none
	Params  []Param
	// Variadic adds the ... marker after the parameters.
	Variadic bool
	// Return is the return type, nil for a function returning no value.
	Return Type
	Blocks []*Block
}

// String renders the function definition.
//
// To always produce valid IL, it fixes up two situations the IL rejects:
//
//   - When the last block falls through (nil Term), it is terminated by a
//     bare ret if the function returns no value, or by hlt otherwise:
//     falling off the end of a function returning a value is unreachable
//     by contract, no return value is invented. A function without blocks
//     gets a single such block.
//   - When the first block is the target of a jump, an empty prelude block
//     is inserted before it, since the IL forbids jumping to the start
//     block. (A start block with phi instructions cannot be fixed that
//     way; it is rejected by qbe.)
func (f *Function) String() string {
	if f.Name == "" {
		panic("ir: function without a name")
	}
	if f.Linkage.Thread {
		panic(fmt.Sprintf("ir: function $%s cannot have thread linkage", f.Name))
	}
	var sb strings.Builder
	sb.WriteString(f.Linkage.String())
	sb.WriteString("function ")
	if f.Return != nil {
		sb.WriteString(abiType(f.Return, "a return type"))
		sb.WriteByte(' ')
	}
	params := make([]string, 0, len(f.Params)+2)
	if f.Env != nil {
		params = append(params, "env "+f.Env.String())
	}
	for _, p := range f.Params {
		params = append(params, p.String())
	}
	if f.Variadic {
		params = append(params, "...")
	}
	fmt.Fprintf(&sb, "$%s(%s) {\n", f.Name, strings.Join(params, ", "))

	end := Terminator(Ret{})
	if f.Return != nil {
		end = Hlt{}
	}
	blocks := f.Blocks
	if len(blocks) == 0 {
		blocks = []*Block{{Label: "start"}}
	}
	if f.jumpsTo(blocks[0].Label) {
		sb.WriteString(Label(uniqueLabel("prelude", blocks)).String())
		sb.WriteByte('\n')
	}
	for i, b := range blocks {
		if b == nil {
			panic(fmt.Sprintf("ir: nil block in function $%s", f.Name))
		}
		if i == len(blocks)-1 && b.Term == nil {
			b = &Block{Label: b.Label, Stmts: b.Stmts, Term: end}
		}
		b.write(&sb)
	}
	sb.WriteString("}")
	return sb.String()
}

func (f *Function) jumpsTo(label string) bool {
	for _, b := range f.Blocks {
		switch t := b.Term.(type) {
		case Jmp:
			if t.Target == label {
				return true
			}
		case Jnz:
			if t.Then == label || t.Else == label {
				return true
			}
		}
	}
	return false
}

func uniqueLabel(hint string, blocks []*Block) string {
	used := make(map[string]bool, len(blocks))
	for _, b := range blocks {
		used[b.Label] = true
	}
	name := hint
	for n := 1; used[name]; n++ {
		name = hint + "." + strconv.Itoa(n)
	}
	return name
}
