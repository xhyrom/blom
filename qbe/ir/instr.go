package ir

import (
	"fmt"
	"strings"
)

// Instr is a regular (non-jump) instruction. Instructions only render their
// right-hand side; the destination and result type live in [Statement].
//
// The instructions of this package are [Binary], [Unary], [Compare], [Load],
// [Store], [Alloc], [Blit], [Call], [VaStart], [VaArg], [Phi] and [Comment].
type Instr interface {
	String() string
}

type resultKind int

const (
	resultRequired resultKind = iota // value instruction: needs %x =t
	resultNone                       // effect only: must not be assigned
	resultOptional                   // call
)

// checked is implemented by the instructions of this package to validate the
// statement they appear in.
type checked interface {
	result() resultKind
	// checkResult validates the base result type of an assignment.
	checkResult(t Basic)
}

func needInteger(t Basic, what string) {
	if t != Word && t != Long {
		panic(fmt.Sprintf("ir: %s needs an integer (w or l) result, got %s", what, t))
	}
}

func needFloat(t Basic, what string) {
	if t != Single && t != Double {
		panic(fmt.Sprintf("ir: %s needs a floating-point (s or d) result, got %s", what, t))
	}
}

func needType(t, want Basic, what string) {
	if t != want {
		panic(fmt.Sprintf("ir: %s needs a %s result, got %s", what, want, t))
	}
}

func needValue(v Value, what string) {
	if v == nil {
		panic(fmt.Sprintf("ir: missing operand for %s", what))
	}
}

// BinOp is a two-operand arithmetic or bitwise operation.
type BinOp int

const (
	Add  BinOp = iota + 1 // add: T(T,T)
	Sub                   // sub: T(T,T)
	Mul                   // mul: T(T,T)
	Div                   // div: T(T,T), signed for integers
	UDiv                  // udiv: I(I,I)
	Rem                   // rem: I(I,I)
	URem                  // urem: I(I,I)
	Or                    // or: I(I,I)
	Xor                   // xor: I(I,I)
	And                   // and: I(I,I)
	Sar                   // sar: I(I,ww), arithmetic shift right
	Shr                   // shr: I(I,ww), logical shift right
	Shl                   // shl: I(I,ww)
)

var binOpNames = [...]string{
	Add: "add", Sub: "sub", Mul: "mul", Div: "div", UDiv: "udiv",
	Rem: "rem", URem: "urem", Or: "or", Xor: "xor", And: "and",
	Sar: "sar", Shr: "shr", Shl: "shl",
}

func (o BinOp) String() string {
	if o < Add || o > Shl {
		panic(fmt.Sprintf("ir: invalid binary operation %d", int(o)))
	}
	return binOpNames[o]
}

// Binary is a two-operand instruction: op left, right.
type Binary struct {
	Op          BinOp
	Left, Right Value
}

func (i Binary) String() string {
	needValue(i.Left, i.Op.String())
	needValue(i.Right, i.Op.String())
	return fmt.Sprintf("%s %s, %s", i.Op, i.Left, i.Right)
}

func (i Binary) result() resultKind { return resultRequired }

func (i Binary) checkResult(t Basic) {
	if i.Op > Div {
		needInteger(t, i.Op.String())
	}
}

// UnOp is a one-operand operation: negation, copy, cast or conversion.
type UnOp int

const (
	Neg    UnOp = iota + 1 // neg: T(T)
	Copy                   // copy: T(T)
	Cast                   // cast: wlsd(sdwl), reinterpret bits
	ExtSW                  // extsw: l(w)
	ExtUW                  // extuw: l(w)
	ExtSH                  // extsh: I(ww)
	ExtUH                  // extuh: I(ww)
	ExtSB                  // extsb: I(ww)
	ExtUB                  // extub: I(ww)
	ExtS                   // exts: d(s)
	TruncD                 // truncd: s(d)
	SToSI                  // stosi: I(ss)
	SToUI                  // stoui: I(ss)
	DToSI                  // dtosi: I(dd)
	DToUI                  // dtoui: I(dd)
	SWToF                  // swtof: F(ww)
	UWToF                  // uwtof: F(ww)
	SLToF                  // sltof: F(ll)
	ULToF                  // ultof: F(ll)
)

var unOpNames = [...]string{
	Neg: "neg", Copy: "copy", Cast: "cast",
	ExtSW: "extsw", ExtUW: "extuw", ExtSH: "extsh", ExtUH: "extuh",
	ExtSB: "extsb", ExtUB: "extub", ExtS: "exts", TruncD: "truncd",
	SToSI: "stosi", SToUI: "stoui", DToSI: "dtosi", DToUI: "dtoui",
	SWToF: "swtof", UWToF: "uwtof", SLToF: "sltof", ULToF: "ultof",
}

func (o UnOp) String() string {
	if o < Neg || o > ULToF {
		panic(fmt.Sprintf("ir: invalid unary operation %d", int(o)))
	}
	return unOpNames[o]
}

// Unary is a one-operand instruction: op value.
type Unary struct {
	Op    UnOp
	Value Value
}

func (i Unary) String() string {
	needValue(i.Value, i.Op.String())
	return fmt.Sprintf("%s %s", i.Op, i.Value)
}

func (i Unary) result() resultKind { return resultRequired }

func (i Unary) checkResult(t Basic) {
	name := i.Op.String()
	switch i.Op {
	case ExtSW, ExtUW:
		needType(t, Long, name)
	case ExtSH, ExtUH, ExtSB, ExtUB, SToSI, SToUI, DToSI, DToUI:
		needInteger(t, name)
	case ExtS:
		needType(t, Double, name)
	case TruncD:
		needType(t, Single, name)
	case SWToF, UWToF, SLToF, ULToF:
		needFloat(t, name)
	}
}

// Cond is the comparison performed by a [Compare] instruction.
type Cond int

const (
	Eq  Cond = iota + 1 // eq: equality (integers and floats)
	Ne                  // ne: inequality (integers and floats)
	Sle                 // sle: signed lower or equal
	Slt                 // slt: signed lower
	Sge                 // sge: signed greater or equal
	Sgt                 // sgt: signed greater
	Ule                 // ule: unsigned lower or equal
	Ult                 // ult: unsigned lower
	Uge                 // uge: unsigned greater or equal
	Ugt                 // ugt: unsigned greater
	Le                  // le: lower or equal (floats)
	Lt                  // lt: lower (floats)
	Ge                  // ge: greater or equal (floats)
	Gt                  // gt: greater (floats)
	O                   // o: ordered, no operand is NaN (floats)
	UO                  // uo: unordered, an operand is NaN (floats)
)

var condNames = [...]string{
	Eq: "eq", Ne: "ne",
	Sle: "sle", Slt: "slt", Sge: "sge", Sgt: "sgt",
	Ule: "ule", Ult: "ult", Uge: "uge", Ugt: "ugt",
	Le: "le", Lt: "lt", Ge: "ge", Gt: "gt", O: "o", UO: "uo",
}

func (c Cond) String() string {
	if c < Eq || c > UO {
		panic(fmt.Sprintf("ir: invalid comparison %d", int(c)))
	}
	return condNames[c]
}

// IsInteger reports whether c can compare integers.
func (c Cond) IsInteger() bool { return c >= Eq && c <= Ugt }

// IsFloat reports whether c can compare floating-point numbers.
func (c Cond) IsFloat() bool { return c == Eq || c == Ne || (c >= Le && c <= UO) }

// Compare compares two operands of type Type and yields 1 or 0 as an integer.
// It prints as c<cond><type>, e.g. csltw or cultl.
type Compare struct {
	Cond        Cond
	Type        Basic // operand type: w, l, s or d
	Left, Right Value
}

func (i Compare) String() string {
	c := i.Cond.String()
	if !i.Type.IsBase() {
		panic(fmt.Sprintf("ir: comparison operands must have a base type, got %d", int(i.Type)))
	}
	if i.Type.IsFloat() && !i.Cond.IsFloat() {
		panic(fmt.Sprintf("ir: comparison %s is not valid for floating-point type %s", c, i.Type))
	}
	if i.Type.IsInteger() && !i.Cond.IsInteger() {
		panic(fmt.Sprintf("ir: comparison %s is not valid for integer type %s", c, i.Type))
	}
	name := "c" + c + i.Type.String()
	needValue(i.Left, name)
	needValue(i.Right, name)
	return fmt.Sprintf("%s %s, %s", name, i.Left, i.Right)
}

func (i Compare) result() resultKind { return resultRequired }

func (i Compare) checkResult(t Basic) { needInteger(t, "comparison") }

// Load reads a value of type Type from memory at Addr.
//
// Sub-word loads must use [SignedByte], [UnsignedByte], [SignedHalf] or
// [UnsignedHalf] to select the extension (loadsb, loadub, loadsh, loaduh).
// A [Word] load prints as loadw, which sign-extends when the result is a
// long; set Signed or Unsigned to force loadsw or loaduw. Signed and
// Unsigned are ignored for the other types.
type Load struct {
	Type     Basic
	Addr     Value
	Signed   bool // Word only: loadsw
	Unsigned bool // Word only: loaduw
}

func (i Load) op() string {
	switch i.Type {
	case Word:
		switch {
		case i.Signed && i.Unsigned:
			panic("ir: a word load cannot be both signed and unsigned")
		case i.Signed:
			return "loadsw"
		case i.Unsigned:
			return "loaduw"
		}
		return "loadw"
	case Long, Single, Double, SignedByte, UnsignedByte, SignedHalf, UnsignedHalf:
		return "load" + i.Type.String()
	case Byte, Half:
		panic(fmt.Sprintf("ir: ambiguous load of %s, use the signed or unsigned variant", i.Type))
	}
	panic(fmt.Sprintf("ir: invalid load type %d", int(i.Type)))
}

func (i Load) String() string {
	op := i.op()
	needValue(i.Addr, op)
	return fmt.Sprintf("%s %s", op, i.Addr)
}

func (i Load) result() resultKind { return resultRequired }

func (i Load) checkResult(t Basic) {
	switch i.Type {
	case Long, Single, Double:
		needType(t, i.Type, i.op())
	default:
		needInteger(t, i.op())
	}
}

// Store writes Value, of type Type, to memory at Addr. Sub-word types store
// the low bits of a word (storeb, storeh).
type Store struct {
	Type        Basic
	Value, Addr Value
}

func (i Store) String() string {
	op := "store" + i.Type.ext().String()
	needValue(i.Value, op)
	needValue(i.Addr, op)
	return fmt.Sprintf("%s %s, %s", op, i.Value, i.Addr)
}

func (i Store) result() resultKind { return resultNone }
func (i Store) checkResult(Basic)  {}

// Alloc allocates Size bytes on the stack, aligned to Align (4, 8 or 16),
// and yields their address as a long.
type Alloc struct {
	Align uint64
	Size  Value
}

func (i Alloc) String() string {
	switch i.Align {
	case 4, 8, 16:
	default:
		panic(fmt.Sprintf("ir: invalid stack allocation alignment %d (want 4, 8 or 16)", i.Align))
	}
	needValue(i.Size, "alloc")
	return fmt.Sprintf("alloc%d %s", i.Align, i.Size)
}

func (i Alloc) result() resultKind  { return resultRequired }
func (i Alloc) checkResult(t Basic) { needType(t, Long, "alloc") }

// Blit copies Size bytes from Src to Dst. The spans must not overlap unless
// they are identical.
type Blit struct {
	Src, Dst Value
	Size     uint64
}

func (i Blit) String() string {
	needValue(i.Src, "blit")
	needValue(i.Dst, "blit")
	return fmt.Sprintf("blit %s, %s, %d", i.Src, i.Dst, i.Size)
}

func (i Blit) result() resultKind { return resultNone }
func (i Blit) checkResult(Basic)  {}

// Arg is a call argument. Type is a base type, a sub-word type or an
// aggregate (in which case Value is a pointer to the aggregate).
type Arg struct {
	Type  Type
	Value Value
}

func (a Arg) String() string {
	needValue(a.Value, "call argument")
	return abiType(a.Type, "a call argument") + " " + a.Value.String()
}

// NotVariadic is the [Call.VariadicAt] value of a call to a function that
// is not variadic.
const NotVariadic = -1

// Call calls Callee with Args. The result type, if any, is the type of the
// enclosing [Statement] and may be a sub-word or aggregate type.
//
// VariadicAt is the index in Args where the ... marker separating named and
// variadic arguments goes, or [NotVariadic] (-1). Mind that the zero value
// 0 means a variadic call without named arguments.
type Call struct {
	Callee     Value
	Env        Value // environment argument, nil for none
	Args       []Arg
	VariadicAt int
}

func (i Call) String() string {
	needValue(i.Callee, "call")
	if i.VariadicAt < NotVariadic || i.VariadicAt > len(i.Args) {
		panic(fmt.Sprintf("ir: variadic marker index %d out of range for %d arguments", i.VariadicAt, len(i.Args)))
	}
	parts := make([]string, 0, len(i.Args)+2)
	if i.Env != nil {
		parts = append(parts, "env "+i.Env.String())
	}
	for n, a := range i.Args {
		if n == i.VariadicAt {
			parts = append(parts, "...")
		}
		parts = append(parts, a.String())
	}
	if i.VariadicAt == len(i.Args) {
		parts = append(parts, "...")
	}
	return fmt.Sprintf("call %s(%s)", i.Callee, strings.Join(parts, ", "))
}

func (i Call) result() resultKind { return resultOptional }
func (i Call) checkResult(Basic)  {}

// VaStart initializes the variable argument list pointed to by List.
type VaStart struct {
	List Value
}

func (i VaStart) String() string {
	needValue(i.List, "vastart")
	return "vastart " + i.List.String()
}

func (i VaStart) result() resultKind { return resultNone }
func (i VaStart) checkResult(Basic)  {}

// VaArg fetches the next argument from the variable argument list pointed
// to by List. The argument type is the result type of the statement.
type VaArg struct {
	List Value
}

func (i VaArg) String() string {
	needValue(i.List, "vaarg")
	return "vaarg " + i.List.String()
}

func (i VaArg) result() resultKind { return resultRequired }
func (i VaArg) checkResult(Basic)  {}

// PhiArg is the value a [Phi] yields when control comes from block Label.
type PhiArg struct {
	Label string
	Value Value
}

// Phi selects a value depending on the predecessor block control came
// from. Phi instructions must come first in their block.
type Phi struct {
	Incoming []PhiArg
}

func (i Phi) String() string {
	if len(i.Incoming) == 0 {
		panic("ir: phi without incoming values")
	}
	parts := make([]string, len(i.Incoming))
	for n, a := range i.Incoming {
		needValue(a.Value, "phi")
		parts[n] = Label(a.Label).String() + " " + a.Value.String()
	}
	return "phi " + strings.Join(parts, ", ")
}

func (i Phi) result() resultKind { return resultRequired }
func (i Phi) checkResult(Basic)  {}

// Comment is a comment line inside a function body. Line breaks in Text are
// replaced by spaces.
type Comment struct {
	Text string
}

func (i Comment) String() string {
	text := strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(i.Text)
	if text == "" {
		return "#"
	}
	return "# " + text
}

func (i Comment) result() resultKind { return resultNone }
func (i Comment) checkResult(Basic)  {}
