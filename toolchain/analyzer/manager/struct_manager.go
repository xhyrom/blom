package manager

import (
	"blom/ast"
)

// StructManager holds the program's struct declarations and the methods
// declared on every type.
type StructManager struct {
	structs map[string]*ast.StructDeclaration
	methods map[string][]*ast.FunctionDeclaration
}

func NewStructManager() *StructManager {
	return &StructManager{
		structs: make(map[string]*ast.StructDeclaration),
		methods: make(map[string][]*ast.FunctionDeclaration),
	}
}

func (m *StructManager) Register(declaration *ast.StructDeclaration) {
	m.structs[declaration.Path.Dotify()] = declaration
}

func (m *StructManager) Get(t ast.StructType) (*ast.StructDeclaration, bool) {
	declaration, ok := m.structs[t.Key()]
	return declaration, ok
}

// RegisterMethod indexes fn as a method if it is one: its first parameter
// is called `self`, and its path ends in the receiver type's name and the
// method name (`fun Vec2::length(self: Vec2*)`, `fun i32::abs(self: i32)`).
func (m *StructManager) RegisterMethod(fn *ast.FunctionDeclaration) {
	if len(fn.Params) == 0 || fn.Params[0].Name.Value != "self" || len(fn.Path.Segments) < 2 {
		return
	}

	receiver := Receiver(fn.Params[0].Type)
	owner := fn.Path.Segments[len(fn.Path.Segments)-2].Value

	if localName(receiver) != owner {
		return
	}

	key := methodKey(receiver, fn.Path.Last().Value)
	m.methods[key] = append(m.methods[key], fn)
}

// Methods returns the methods called name declared on receiver.
func (m *StructManager) Methods(receiver ast.Type, name string) []*ast.FunctionDeclaration {
	return m.methods[methodKey(Receiver(receiver), name)]
}

// Receiver strips one level of pointer: methods on T are callable on T*.
func Receiver(t ast.Type) ast.Type {
	if pointer, ok := t.(ast.PointerType); ok {
		return pointer.Inner
	}

	return t
}

func methodKey(receiver ast.Type, name string) string {
	if s, ok := receiver.(ast.StructType); ok {
		return s.Key() + "#" + name
	}

	return receiver.String() + "#" + name
}

func localName(t ast.Type) string {
	if s, ok := t.(ast.StructType); ok {
		segments := s.Name
		for i := len(segments) - 1; i >= 0; i-- {
			if segments[i] == '.' {
				return segments[i+1:]
			}
		}
		return segments
	}

	return t.String()
}
