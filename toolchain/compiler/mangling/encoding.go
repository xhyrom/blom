package mangling

import (
	"blom/ast"
	"fmt"
	"hash/fnv"
	"strconv"
	"strings"
)

type MangledName string

type Encoder struct {
	// short keeps symbols within the 80 byte identifier limit of qbe
	// releases before 1.3 (see Shorten).
	short bool
}

func NewEncoder() *Encoder {
	return &Encoder{}
}

// NewShortEncoder returns an encoder that shortens long symbols.
func NewShortEncoder() *Encoder {
	return &Encoder{short: true}
}

// format: _Z + name + paramTypes + _R + returnType, where a nested name is
// N<length><component>...E and a component with type arguments is followed
// by I<types>E (`List<i32>::push` -> N4ListIiE4pushE).
func (e *Encoder) EncodeFunctionName(path ast.Path, params []ast.Type, returnType ast.Type) MangledName {
	var sb strings.Builder

	sb.WriteString("_Z")

	if len(path.Segments) > 1 || path.HasTypeArgs() {
		sb.WriteString("N")
		for _, segment := range path.Segments {
			sb.WriteString(strconv.Itoa(len(segment.Value)))
			sb.WriteString(segment.Value)
			sb.WriteString(e.encodeArgs(segment.TypeArgs))
		}
		sb.WriteString("E")
	} else {
		name := path.Plain()
		sb.WriteString(strconv.Itoa(len(name)))
		sb.WriteString(name)
	}

	if len(params) == 0 {
		sb.WriteString("v") // void parameter list
	} else {
		for _, param := range params {
			sb.WriteString(string(e.encodeType(param)))
		}
	}

	sb.WriteString("_R")
	sb.WriteString(string(e.encodeType(returnType)))

	if e.short {
		return MangledName(Shorten(sb.String()))
	}

	return MangledName(sb.String())
}

// MaxSymbolLength keeps symbols within the 80 byte identifier limit of qbe
// releases before 1.3.
const MaxSymbolLength = 72

// Shorten keeps a long name (from generics) within MaxSymbolLength: a
// readable prefix and a hash of the whole name. Shortened symbols can't be
// demangled; this is only needed for qbe older than 1.3.
func Shorten(name string) string {
	if len(name) <= MaxSymbolLength {
		return name
	}

	hash := fnv.New64a()
	hash.Write([]byte(name))
	suffix := fmt.Sprintf(".h%016x", hash.Sum64())

	return name[:MaxSymbolLength-len(suffix)] + suffix
}

func (e *Encoder) encodeArgs(args []ast.Type) string {
	if len(args) == 0 {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("I")
	for _, arg := range args {
		sb.WriteString(e.encodeType(arg))
	}
	sb.WriteString("E")
	return sb.String()
}

func (e *Encoder) encodeType(t ast.Type) string {
	if t.IsPointer() {
		ptrType := t.(ast.PointerType)
		return "P" + e.encodeType(ptrType.Inner)
	}

	if t.IsFunction() {
		fnType := t.(ast.FunctionType)
		var sb strings.Builder
		sb.WriteString("F")

		// return type
		sb.WriteString(e.encodeType(fnType.ReturnType))

		// parameter types
		for _, arg := range fnType.Arguments {
			sb.WriteString(e.encodeType(arg))
		}

		sb.WriteString("E") // end of function type
		return sb.String()
	}

	switch t := t.(type) {
	case ast.SliceType:
		return "Q" + e.encodeType(t.Element)
	case ast.ArrayType:
		return fmt.Sprintf("A%d_%s", t.Length, e.encodeType(t.Element))
	}

	// structs: X<length><dotted name>, symbols can't contain '::'
	if structType, ok := t.(ast.StructType); ok {
		return fmt.Sprintf("X%d%s", len(structType.Name), structType.Name) + e.encodeArgs(structType.Args.List())
	}

	// basic type
	if code, ok := TypeCodeMap[t.String()]; ok {
		return string(code)
	}

	// unknown type - prefix with X and length
	typeStr := t.String()
	return fmt.Sprintf("X%d%s", len(typeStr), typeStr)
}
