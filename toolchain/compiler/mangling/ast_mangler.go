package mangling

import (
	"blom/analyzer/types"
	"blom/ast"
)

// ASTMangler renames functions (and the calls to them) to mangled symbols
// that encode their path and signature, so overloads get distinct names.
type ASTMangler struct {
	encoder         *Encoder
	functionNameMap map[*ast.FunctionDeclaration]string
}

// NewASTMangler returns a mangler; short shortens long symbols for qbe
// releases before 1.3.
func NewASTMangler(short bool) *ASTMangler {
	encoder := NewEncoder()
	if short {
		encoder = NewShortEncoder()
	}

	return &ASTMangler{
		encoder:         encoder,
		functionNameMap: make(map[*ast.FunctionDeclaration]string),
	}
}

func (m *ASTMangler) Mangle(program *ast.Program, analysisContext *types.AnalysisContext) {
	for _, node := range program.Body {
		fn, ok := node.(*ast.FunctionDeclaration)
		if !ok || shouldSkipMangling(fn) {
			continue
		}

		paramTypes := make([]ast.Type, len(fn.Params))
		for i, param := range fn.Params {
			paramTypes[i] = param.Type
		}

		m.functionNameMap[fn] = string(m.encoder.EncodeFunctionName(fn.Path, paramTypes, fn.Return))
	}

	// rename calls first: they are looked up by their declaration
	ast.Inspect(program, func(node ast.Node) bool {
		if call, ok := node.(*ast.FunctionCall); ok {
			if fn, exists := analysisContext.FunctionCalls[call]; exists {
				if name, mangled := m.functionNameMap[fn]; mangled {
					call.Path = symbolPath(name, call.Path)
				}
			}
		}

		return true
	})

	for fn, name := range m.functionNameMap {
		fn.Path = symbolPath(name, fn.Path)
	}
}

func symbolPath(name string, original ast.Path) ast.Path {
	return ast.Path{
		Segments: []ast.IdentifierLiteral{{Value: name, Loc: original.Loc}},
		Loc:      original.Loc,
	}
}
