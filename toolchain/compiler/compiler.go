package compiler

import (
	"blom/analyzer"
	"blom/ast"
	"blom/compiler/codegen"
	"blom/compiler/mangling"
	"blom/compiler/resolver"
)

// Options configure how a program is compiled.
type Options struct {
	// StdPath is the directory holding the standard library (`std/io.blom`
	// is imported from `<StdPath>/io.blom`).
	StdPath string
	// SearchPaths are extra directories searched for imported modules after
	// the directory of the importing file.
	SearchPaths []string
	// ShortSymbols keeps every name within 80 bytes, for qbe releases
	// before 1.3.
	ShortSymbols bool
}

type Compiler struct {
	sourceFile string
	codegen    *codegen.Codegen
	options    Options
}

func New(sourceFile string, codegen *codegen.Codegen, options Options) *Compiler {
	return &Compiler{
		sourceFile: sourceFile,
		codegen:    codegen,
		options:    options,
	}
}

func (c *Compiler) Compile(program *ast.Program) (string, error) {
	modules := resolver.NewModuleResolver(c.options.StdPath, resolver.MergeModules)
	for _, path := range c.options.SearchPaths {
		modules.AddSearchPath(path)
	}

	program, err := modules.ResolveProgram(c.sourceFile, program)
	if err != nil {
		return "", err
	}

	analyzer := analyzer.New(c.sourceFile, program)
	analyzer.Analyze()

	mangler := mangling.NewASTMangler(c.options.ShortSymbols)
	mangler.Mangle(program, analyzer.GetAnalysisContext())

	demangler := mangling.NewNativeDemangler()
	demangler.Demangle(program, analyzer.GetAnalysisContext())

	return c.codegen.Generate(program, c.options.ShortSymbols), nil
}
