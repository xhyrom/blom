package mangling

import (
	"blom/analyzer/types"
	"blom/ast"
)

// NativeDemangler strips the module namespace from native (and @nomangle)
// functions and the calls to them, so they link against plain C symbols.
type NativeDemangler struct{}

func NewNativeDemangler() *NativeDemangler {
	return &NativeDemangler{}
}

func (d *NativeDemangler) Demangle(program *ast.Program, analysisContext *types.AnalysisContext) {
	ast.Inspect(program, func(node ast.Node) bool {
		if call, ok := node.(*ast.FunctionCall); ok {
			if fn, exists := analysisContext.FunctionCalls[call]; exists && isPlainSymbol(fn) {
				call.Path = lastSegment(call.Path)
			}
		}

		return true
	})

	for _, node := range program.Body {
		if fn, ok := node.(*ast.FunctionDeclaration); ok && isPlainSymbol(fn) {
			fn.Path = lastSegment(fn.Path)
		}
	}
}

func isPlainSymbol(fn *ast.FunctionDeclaration) bool {
	return fn.HasAnnotation(ast.Native) || fn.HasAnnotation(ast.NoMangle)
}

func lastSegment(path ast.Path) ast.Path {
	if len(path.Segments) <= 1 {
		return path
	}

	return ast.Path{
		Segments: []ast.IdentifierLiteral{path.Segments[len(path.Segments)-1]},
		Loc:      path.Loc,
	}
}
