package ast

import "blom/tokens"

type Call interface {
	Node
	isCall()
}

type FunctionCall struct {
	Path Path
	Args []Node
	// ArgNames parallels Args; nil entries are positional arguments. The
	// analyzer normalizes them into declaration order and clears this slice.
	ArgNames []*IdentifierLiteral
	// Variant is set when the call constructs an enum variant.
	Variant *VariantRef
	Loc     tokens.Location
}

func (f FunctionCall) Kind() NodeKind {
	return FunctionCallNode
}

func (f FunctionCall) Location() tokens.Location {
	return f.Loc
}

func (f FunctionCall) isCall() {}

// MethodCall is `receiver.name(args)`. The analyzer resolves it to a call of
// the method's function with the receiver as the first argument (Resolved).
type MethodCall struct {
	Callee   Node
	Args     []Node
	ArgNames []*IdentifierLiteral
	Resolved *FunctionCall
	// Builtin names a method the compiler provides itself (`len` on
	// strings); Resolved is nil then.
	Builtin string
	// Dynamic is set for a call on an interface value, dispatched through
	// its vtable.
	Dynamic *DynamicCall
	Loc     tokens.Location
}

// DynamicCall describes a method called through an interface value.
type DynamicCall struct {
	Slot   int // the method's index in the interface (and vtable)
	Params []Type
	Return Type
}

func (m MethodCall) Kind() NodeKind {
	return MethodCallNode
}

func (m MethodCall) Location() tokens.Location {
	return m.Loc
}

func (m MethodCall) isCall() {}

type InfixCall struct {
	*FunctionCall
	*MethodCall
	Loc tokens.Location
}

func (i InfixCall) Kind() NodeKind {
	return InfixCallNode
}

func (i InfixCall) Location() tokens.Location {
	return i.Loc
}

func (i InfixCall) isCall() {}

// Explicit interface implementation
var _ Call = (*FunctionCall)(nil)
var _ Call = (*MethodCall)(nil)
var _ Call = (*InfixCall)(nil)
