package ir

import (
	"fmt"
	"strings"
)

// Type is a QBE type: either a [Basic] type or an [*Aggregate].
type Type interface {
	// String returns the IL spelling of the type (w, sb, :name, ...).
	String() string
	// Size returns the size of a value of the type in bytes.
	Size() uint64
	// Align returns the alignment of the type in bytes.
	Align() uint64
}

// Basic is one of QBE's builtin types: the base types (w, l, s, d), the
// extended types (b, h) and the signed/unsigned sub-word types used for C
// interfacing (sb, ub, sh, uh).
//
// The zero value is not a valid type.
type Basic int

const (
	Word         Basic = iota + 1 // w: 32-bit integer
	Long                          // l: 64-bit integer (also pointers)
	Single                        // s: 32-bit float
	Double                        // d: 64-bit float
	Byte                          // b: 8-bit integer (data and aggregates only)
	Half                          // h: 16-bit integer (data and aggregates only)
	SignedByte                    // sb: signed 8-bit integer
	UnsignedByte                  // ub: unsigned 8-bit integer
	SignedHalf                    // sh: signed 16-bit integer
	UnsignedHalf                  // uh: unsigned 16-bit integer
)

var basicNames = [...]string{
	Word:         "w",
	Long:         "l",
	Single:       "s",
	Double:       "d",
	Byte:         "b",
	Half:         "h",
	SignedByte:   "sb",
	UnsignedByte: "ub",
	SignedHalf:   "sh",
	UnsignedHalf: "uh",
}

func (b Basic) valid() bool { return b >= Word && b <= UnsignedHalf }

func (b Basic) mustValid() {
	if !b.valid() {
		panic(fmt.Sprintf("ir: invalid basic type %d", int(b)))
	}
}

// String returns the IL spelling of the type. It panics on an invalid Basic.
func (b Basic) String() string {
	b.mustValid()
	return basicNames[b]
}

// IsInteger reports whether b is an integer type (everything but s and d).
func (b Basic) IsInteger() bool { return b.valid() && !b.IsFloat() }

// IsFloat reports whether b is s or d.
func (b Basic) IsFloat() bool { return b == Single || b == Double }

// IsBase reports whether b is one of the base types w, l, s or d, the only
// types temporaries can have.
func (b Basic) IsBase() bool { return b >= Word && b <= Double }

// IsSubWord reports whether b is one of sb, ub, sh or uh.
func (b Basic) IsSubWord() bool { return b >= SignedByte && b <= UnsignedHalf }

// Base returns the base type used to hold values of type b in temporaries:
// every type narrower than a word maps to [Word], base types map to
// themselves.
func (b Basic) Base() Basic {
	b.mustValid()
	if b.IsBase() {
		return b
	}
	return Word
}

// Size returns the size of the type in bytes.
func (b Basic) Size() uint64 {
	switch b {
	case Byte, SignedByte, UnsignedByte:
		return 1
	case Half, SignedHalf, UnsignedHalf:
		return 2
	case Word, Single:
		return 4
	case Long, Double:
		return 8
	}
	b.mustValid()
	return 0
}

// Align returns the natural alignment of the type, equal to its size.
func (b Basic) Align() uint64 { return b.Size() }

// ext returns the extended type (EXTTY) matching b: sub-word types lose their
// signedness.
func (b Basic) ext() Basic {
	switch b {
	case SignedByte, UnsignedByte:
		return Byte
	case SignedHalf, UnsignedHalf:
		return Half
	}
	b.mustValid()
	return b
}

// Field is a member of an [Aggregate]: Count consecutive values of Type.
type Field struct {
	Type Type // a Basic or an *Aggregate
	// Count is the number of consecutive items (C array length). Both 0 and 1
	// mean a single item.
	Count uint64
}

func (f Field) count() uint64 {
	if f.Count == 0 {
		return 1
	}
	return f.Count
}

func (f Field) String() string {
	var t string
	switch ft := f.Type.(type) {
	case Basic:
		t = ft.ext().String()
	case *Aggregate:
		t = ft.String()
	case nil:
		panic("ir: aggregate field without a type")
	default:
		panic(fmt.Sprintf("ir: unsupported aggregate field type %T", f.Type))
	}
	if f.count() > 1 {
		return fmt.Sprintf("%s %d", t, f.count())
	}
	return t
}

// Aggregate is a user-defined aggregate type (type :name = ...). Three forms
// exist:
//
//   - a regular (struct) type, described by Fields;
//   - a union type, described by Union, one field list per variant;
//   - an opaque type of Opaque bytes, for which Alignment is mandatory.
//
// Size and alignment follow the C layout rules applied by qbe: every field is
// aligned to its natural alignment, the aggregate is aligned to the largest
// of its field alignments and the explicit Alignment, and its size is rounded
// up to that alignment (except for opaque types, whose size is given).
//
// As a [Type], an aggregate prints as :name; [Aggregate.Definition] renders
// the type definition.
type Aggregate struct {
	Name string
	// Alignment is the explicit alignment in bytes (a power of two), or 0 for
	// the natural alignment of the fields. It can only raise the alignment.
	//
	// The field is not called Align because Align is a method of [Type].
	Alignment uint64
	Fields    []Field
	// Union, when not empty, makes this a union type whose variants are
	// the given field lists. Fields must then be empty.
	Union [][]Field
	// Opaque, when non-zero, makes this an opaque type of the given size.
	// Fields and Union must then be empty and Alignment must be set.
	Opaque uint64
}

// String returns the type reference :name.
func (a *Aggregate) String() string {
	if a.Name == "" {
		panic("ir: aggregate type without a name")
	}
	return ":" + a.Name
}

func (a *Aggregate) check() {
	if a.Alignment&(a.Alignment-1) != 0 {
		panic(fmt.Sprintf("ir: alignment %d of type :%s is not a power of two", a.Alignment, a.Name))
	}
	if a.Opaque > 0 {
		if a.Alignment == 0 {
			panic(fmt.Sprintf("ir: opaque type :%s needs an explicit alignment", a.Name))
		}
		if len(a.Fields) > 0 || len(a.Union) > 0 {
			panic(fmt.Sprintf("ir: opaque type :%s cannot have fields", a.Name))
		}
	}
	if len(a.Union) > 0 && len(a.Fields) > 0 {
		panic(fmt.Sprintf("ir: union type :%s cannot also have fields", a.Name))
	}
}

func alignUp(n, a uint64) uint64 {
	if a <= 1 {
		return n
	}
	return (n + a - 1) / a * a
}

// layout computes the unpadded size and the alignment of a field list.
func layout(fields []Field) (size, align uint64) {
	align = 1
	for _, f := range fields {
		if f.Type == nil {
			panic("ir: aggregate field without a type")
		}
		a := f.Type.Align()
		size = alignUp(size, a) + f.Type.Size()*f.count()
		align = max(align, a)
	}
	return size, align
}

func (a *Aggregate) layout() (size, align uint64) {
	a.check()
	if a.Opaque > 0 {
		return a.Opaque, a.Alignment
	}
	if len(a.Union) > 0 {
		align = 1
		for _, v := range a.Union {
			s, al := layout(v)
			size, align = max(size, s), max(align, al)
		}
	} else {
		size, align = layout(a.Fields)
	}
	align = max(align, a.Alignment)
	return alignUp(size, align), align
}

// Size returns the size of the aggregate in bytes, including trailing padding.
func (a *Aggregate) Size() uint64 {
	s, _ := a.layout()
	return s
}

// Align returns the alignment of the aggregate in bytes.
func (a *Aggregate) Align() uint64 {
	_, al := a.layout()
	return al
}

func fieldList(fields []Field) string {
	if len(fields) == 0 {
		return "{ }"
	}
	parts := make([]string, len(fields))
	for i, f := range fields {
		parts[i] = f.String()
	}
	return "{ " + strings.Join(parts, ", ") + " }"
}

// Definition returns the IL type definition, e.g.
// "type :pair = align 8 { w, l 2 }".
func (a *Aggregate) Definition() string {
	a.check()
	var sb strings.Builder
	fmt.Fprintf(&sb, "type %s = ", a)
	if a.Alignment != 0 {
		fmt.Fprintf(&sb, "align %d ", a.Alignment)
	}
	switch {
	case a.Opaque > 0:
		fmt.Fprintf(&sb, "{ %d }", a.Opaque)
	case len(a.Union) > 0:
		sb.WriteString("{ ")
		for i, v := range a.Union {
			if i > 0 {
				sb.WriteByte(' ')
			}
			sb.WriteString(fieldList(v))
		}
		sb.WriteString(" }")
	default:
		sb.WriteString(fieldList(a.Fields))
	}
	return sb.String()
}

// deps returns the aggregates referenced by a's fields, in order.
func (a *Aggregate) deps() []*Aggregate {
	var out []*Aggregate
	visit := func(fields []Field) {
		for _, f := range fields {
			if d, ok := f.Type.(*Aggregate); ok {
				out = append(out, d)
			}
		}
	}
	visit(a.Fields)
	for _, v := range a.Union {
		visit(v)
	}
	return out
}

// abiType checks that t can be used where QBE expects an ABITY (function
// parameters, arguments and return types, call results): a base type, a
// sub-word type or an aggregate.
func abiType(t Type, what string) string {
	switch t := t.(type) {
	case Basic:
		if !t.IsBase() && !t.IsSubWord() {
			panic(fmt.Sprintf("ir: type %s cannot be used for %s (use a base, sub-word or aggregate type)", t, what))
		}
		return t.String()
	case *Aggregate:
		return t.String()
	case nil:
		panic(fmt.Sprintf("ir: missing type for %s", what))
	default:
		panic(fmt.Sprintf("ir: unsupported type %T for %s", t, what))
	}
}
