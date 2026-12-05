package codegen

import (
	"blom/ast"
	"blom/compiler/codegen/qbe"
)

type Backend int

const (
	QBE Backend = iota
	LLVM
)

type Codegen struct {
	Backend Backend
}

func New(backend Backend) *Codegen {
	return &Codegen{Backend: backend}
}

// Generate compiles program; shortSymbols keeps type names within the
// identifier limit of qbe releases before 1.3.
func (c Codegen) Generate(program *ast.Program, shortSymbols bool) string {
	switch c.Backend {
	case QBE:
		qbe := qbe.New()
		qbe.ShortSymbols = shortSymbols
		qbe.Generate(program)

		return qbe.Emit()
	}

	panic("unsupported codegen backend")
}
