package ir

import (
	"fmt"
	"strconv"
	"strings"
)

// Data is a data definition: a global object initialized with Items, which
// are packed (the generator emits any padding with [DataZero]).
type Data struct {
	Linkage Linkage
	Name    string
	// Align is the alignment in bytes, or 0 for the platform's default.
	Align uint64
	Items []DataItem
}

// DataItem is a field of a [Data] definition: [DataValues] or [DataZero].
type DataItem interface {
	String() string
	dataItem()
}

// DataValue is an initializer inside [DataValues]: [Int], [Float32],
// [Float64], [DataString] or [DataSymbol].
type DataValue interface {
	String() string
	dataValue()
}

func (Int) dataValue()     {}
func (Float32) dataValue() {}
func (Float64) dataValue() {}

// DataValues is a sequence of Values stored as consecutive fields of type
// Type. Sub-word types are stored as plain bytes or halves.
type DataValues struct {
	Type   Basic
	Values []DataValue
}

func (d DataValues) String() string {
	t := d.Type.ext().String()
	if len(d.Values) == 0 {
		panic(fmt.Sprintf("ir: data field %s without values", t))
	}
	var sb strings.Builder
	sb.WriteString(t)
	for i, v := range d.Values {
		if v == nil {
			panic("ir: nil data value")
		}
		// qbe (1.2) misreads a symbol without offset directly followed by a
		// symbol or a string in the same field ("l $a $b" stores $b twice),
		// so a new field of the same type starts after each symbol. The
		// layout is unchanged as data fields are packed.
		if i > 0 {
			if _, ok := d.Values[i-1].(DataSymbol); ok {
				sb.WriteString(", " + t)
			}
		}
		sb.WriteByte(' ')
		sb.WriteString(v.String())
	}
	return sb.String()
}

func (DataValues) dataItem() {}

// DataZero is a zero-initialized field of Size bytes.
type DataZero struct {
	Size uint64
}

func (d DataZero) String() string { return "z " + strconv.FormatUint(d.Size, 10) }
func (DataZero) dataItem()        {}

// DataString is a string initializer. It is escaped byte by byte, so any
// byte sequence (including UTF-8 text and NUL bytes) round-trips. It is not
// NUL-terminated; see [NewStringData].
type DataString string

func (s DataString) String() string { return quote(string(s)) }
func (DataString) dataValue()       {}

// DataSymbol is the address of global Name plus Offset bytes.
type DataSymbol struct {
	Name   string
	Offset int64
}

func (s DataSymbol) String() string {
	if s.Name == "" {
		panic("ir: data symbol without a name")
	}
	if s.Offset == 0 {
		return "$" + s.Name
	}
	return fmt.Sprintf("$%s + %d", s.Name, s.Offset)
}

func (DataSymbol) dataValue() {}

// quote returns s as a double-quoted literal understood by qbe and the
// assembler it feeds: printable ASCII is kept, except " and \ which are
// backslash-escaped; every other byte becomes a 3-digit octal escape.
func quote(s string) string {
	var sb strings.Builder
	sb.Grow(len(s) + 2)
	sb.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '"' || c == '\\':
			sb.WriteByte('\\')
			sb.WriteByte(c)
		case c >= 0x20 && c < 0x7f:
			sb.WriteByte(c)
		default:
			sb.WriteByte('\\')
			sb.WriteByte('0' + c>>6)
			sb.WriteByte('0' + c>>3&7)
			sb.WriteByte('0' + c&7)
		}
	}
	sb.WriteByte('"')
	return sb.String()
}

// String renders the data definition.
func (d *Data) String() string {
	if d.Name == "" {
		panic("ir: data without a name")
	}
	var sb strings.Builder
	sb.WriteString(d.Linkage.String())
	fmt.Fprintf(&sb, "data $%s = ", d.Name)
	if d.Align != 0 {
		fmt.Fprintf(&sb, "align %d ", d.Align)
	}
	if len(d.Items) == 0 {
		sb.WriteString("{ }")
		return sb.String()
	}
	parts := make([]string, len(d.Items))
	for i, it := range d.Items {
		if it == nil {
			panic(fmt.Sprintf("ir: nil item in data $%s", d.Name))
		}
		parts[i] = it.String()
	}
	fmt.Fprintf(&sb, "{ %s }", strings.Join(parts, ", "))
	return sb.String()
}

// NewStringData returns a local definition of global name holding the bytes
// of s, followed by a NUL byte when nulTerminated is set.
func NewStringData(name string, s string, nulTerminated bool) *Data {
	d := &Data{Name: name}
	if s != "" {
		d.Items = append(d.Items, DataValues{Type: Byte, Values: []DataValue{DataString(s)}})
	}
	if nulTerminated {
		d.Items = append(d.Items, DataValues{Type: Byte, Values: []DataValue{Int(0)}})
	}
	return d
}
