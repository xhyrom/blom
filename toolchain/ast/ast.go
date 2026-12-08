package ast

import (
	"blom/tokens"
)

type NodeKind int

const (
	ProgramNode NodeKind = iota
	IdentifierNode
	CharNode
	StringNode
	IntNode
	FloatNode
	BooleanNode

	BinaryExpressionNode
	UnaryExpressionNode
	VariableDeclarationNode
	AssignmentNode
	ReturnNode
	DeferNode
	BlockNode
	IfNode
	WhileLoopNode
	AnnotationNode
	FunctionDeclarationNode
	FunctionCallNode
	MethodCallNode
	InfixCallNode

	ImportNode
	FieldNode
	PathNode
	GroupedExpressionNode
	BreakNode
	ContinueNode
	CastNode
	StructDeclarationNode
	StructLiteralNode
	SizeOfNode
	IndexNode
	SliceNode
	RangeNode
	ForInNode
	InterpolatedStringNode
	FormatArgumentNode
	ArrayLiteralNode
	InterfaceDeclarationNode
	MatchNode
)

type Node interface {
	Kind() NodeKind
	Location() tokens.Location
}

type Program struct {
	Body []Node

	// Interfaces names the interfaces (by plain name) and Vtables lists the
	// (interface, struct) pairs converted to interface values; the analyzer
	// fills them for codegen.
	Interfaces map[string]bool
	Vtables    []*Vtable
}

// Vtable maps the methods of an interface, in declaration order, to the
// methods of a struct implementing it.
type Vtable struct {
	Interface StructType
	Type      StructType
	Methods   []*FunctionDeclaration
}

func NewProgram() *Program {
	return &Program{
		Body: []Node{},
	}
}

func (p Program) Kind() NodeKind {
	return ProgramNode
}

func (p Program) Location() tokens.Location {
	return tokens.Location{}
}
