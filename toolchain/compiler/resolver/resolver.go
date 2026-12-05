package resolver

import (
	"blom/ast"
	"blom/debug"
	"blom/parser"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ModuleResolver merges a program and everything it imports into a single
// program. Every module lives in its own namespace: a function `area`
// declared in `geo/shapes.blom` becomes `geo::shapes::area`, and every call is
// resolved against the declarations and imports of the file it appears in.
type ModuleResolver struct {
	StandardLibPath string
	Mode            ResolveMode
	SearchPaths     []string

	modules  map[string]*module // by absolute file path
	order    []*module          // dependencies first
	prefixes map[string]string  // namespace -> file, to keep namespaces unique

	// the type parameters of the generic declaration being qualified; they
	// are left as they are
	params map[string]bool
}

type module struct {
	file      string
	namespace []string
	program   *ast.Program
	imports   map[string]*module // alias -> module
	// declared maps a function path local to the module ("i64.max") to
	// whether any declaration with that path is public.
	declared map[string]bool
	// types maps struct names declared in the module to whether they are
	// public.
	types map[string]bool
}

func NewModuleResolver(stdLibPath string, mode ResolveMode) *ModuleResolver {
	return &ModuleResolver{
		StandardLibPath: stdLibPath,
		Mode:            mode,
		SearchPaths:     []string{},
		modules:         make(map[string]*module),
		prefixes:        make(map[string]string),
	}
}

func (r *ModuleResolver) AddSearchPath(path string) {
	r.SearchPaths = append(r.SearchPaths, path)
}

// ResolveProgram returns a program holding the declarations of sourceFile
// and all modules it (transitively) imports, with qualified names.
func (r *ModuleResolver) ResolveProgram(sourceFile string, program *ast.Program) (*ast.Program, error) {
	if r.Mode != MergeModules {
		return program, nil
	}

	if _, err := r.load(sourceFile, program, nil); err != nil {
		return nil, err
	}

	result := ast.NewProgram()
	for _, mod := range r.order {
		r.qualify(mod)

		for _, node := range mod.program.Body {
			if _, isImport := node.(*ast.Import); !isImport {
				result.Body = append(result.Body, node)
			}
		}
	}

	return result, nil
}

// load registers file (already parsed into program) and loads its imports.
// Import cycles are fine: a module is registered before its imports load.
func (r *ModuleResolver) load(file string, program *ast.Program, namespace []string) (*module, error) {
	abs, err := filepath.Abs(file)
	if err != nil {
		return nil, err
	}

	mod := &module{
		file:      abs,
		namespace: namespace,
		program:   program,
		imports:   make(map[string]*module),
		declared:  make(map[string]bool),
		types:     make(map[string]bool),
	}
	r.modules[abs] = mod

	for _, node := range program.Body {
		switch node := node.(type) {
		case *ast.FunctionDeclaration:
			key := node.Path.Plain()
			mod.declared[key] = mod.declared[key] || node.HasAnnotation(ast.Public)
		case *ast.StructDeclaration:
			mod.types[node.Path.Plain()] = node.HasAnnotation(ast.Public)
		}
	}

	for _, node := range program.Body {
		imp, ok := node.(*ast.Import)
		if !ok {
			continue
		}

		dependency, err := r.loadImport(file, imp)
		if err != nil {
			return nil, err
		}

		alias := imp.Alias
		if alias == "" {
			alias = imp.Path[strings.LastIndex(imp.Path, "/")+1:]
		}

		if previous, exists := mod.imports[alias]; exists && previous != dependency {
			dbg := debug.NewSourceLocationFromNode(file, imp)
			dbg.ThrowError(
				fmt.Sprintf("Module name '%s' is already used by another import", alias),
				true,
				debug.NewHint("Give one of the imports a different name", " as other"),
			)
		}

		mod.imports[alias] = dependency
	}

	r.order = append(r.order, mod)
	return mod, nil
}

func (r *ModuleResolver) loadImport(importingFile string, imp *ast.Import) (*module, error) {
	modulePath, err := r.findModulePath(importingFile, imp.Path)
	if err != nil {
		hint := "Make sure the module exists next to the importing file or in a search path (-I)"
		if strings.HasPrefix(imp.Path, "std/") {
			hint = "Make sure the standard library is installed, or point $BLOM_STD at it"
		}

		dbg := debug.NewSourceLocationFromNode(importingFile, imp)
		dbg.ThrowError(fmt.Sprintf("Cannot find module '%s'", imp.Path), true, debug.NewHint(hint, ""))
		return nil, err
	}

	abs, err := filepath.Abs(modulePath)
	if err != nil {
		return nil, err
	}

	if mod, ok := r.modules[abs]; ok {
		return mod, nil
	}

	content, err := os.ReadFile(modulePath)
	if err != nil {
		return nil, err
	}

	program := parser.New(modulePath).AST(modulePath, string(content))

	return r.load(modulePath, program, r.namespaceFor(imp.Path, abs))
}

// namespaceFor derives a unique namespace from an import path.
func (r *ModuleResolver) namespaceFor(importPath string, file string) []string {
	segments := strings.Split(importPath, "/")

	namespace := segments
	for i := 2; ; i++ {
		key := strings.Join(namespace, ".")
		if owner, taken := r.prefixes[key]; !taken || owner == file {
			r.prefixes[key] = file
			return namespace
		}

		// two different files imported under the same path (relative
		// imports from different directories): disambiguate
		namespace = append(append([]string{}, segments...), fmt.Sprintf("m%d", i))
	}
}

// qualify prefixes the module's declarations with its namespace and resolves
// every call path in it.
func (r *ModuleResolver) qualify(mod *module) {
	for _, node := range mod.program.Body {
		switch node := node.(type) {
		case *ast.StructDeclaration:
			r.params = setOf(node.TypeParams)
			node.Path = withNamespace(mod.namespace, node.Path)
			for i := range node.Fields {
				node.Fields[i].Type = r.resolveType(mod, node.Fields[i].Type, node)
			}
			r.params = nil
		case *ast.FunctionDeclaration:
			r.qualifyFunction(mod, node)
		}
	}
}

func (r *ModuleResolver) qualifyFunction(mod *module, fn *ast.FunctionDeclaration) {
	r.params = setOf(fn.TypeParams)
	defer func() { r.params = nil }()

	fn.Path = withNamespace(mod.namespace, fn.Path)

	for i := range fn.Params {
		fn.Params[i].Type = r.resolveType(mod, fn.Params[i].Type, fn)
	}
	fn.Return = r.resolveType(mod, fn.Return, fn)

	if fn.Block == nil {
		return
	}

	ast.Inspect(fn.Block, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FunctionCall:
			node.Path = r.resolveCall(mod, node.Path)
			for i := range node.Path.Segments {
				for j, arg := range node.Path.Segments[i].TypeArgs {
					node.Path.Segments[i].TypeArgs[j] = r.resolveType(mod, arg, node)
				}
			}
		case *ast.VariableDeclaration:
			node.Type = r.resolveType(mod, node.Type, node)
		case *ast.Cast:
			node.Type = r.resolveType(mod, node.Type, node)
		case *ast.SizeOf:
			node.Type = r.resolveType(mod, node.Type, node)
		case *ast.StructLiteral:
			node.Type = r.resolveType(mod, node.Type, node).(ast.StructType)
		}

		return true
	})
}

// resolveType qualifies the struct names inside t as seen from mod.
func (r *ModuleResolver) resolveType(mod *module, t ast.Type, at ast.Node) ast.Type {
	switch t := t.(type) {
	case ast.PointerType:
		return ast.NewPointer(r.resolveType(mod, t.Inner, at))
	case ast.ArrayType:
		return ast.ArrayType{Element: r.resolveType(mod, t.Element, at), Length: t.Length}
	case ast.SliceType:
		return ast.SliceType{Element: r.resolveType(mod, t.Element, at)}
	case ast.StructType:
		if r.params[t.Name] && t.Args == nil {
			return t
		}

		// resolve the type arguments, then the struct itself
		var args []ast.Type
		for _, arg := range t.Args.List() {
			args = append(args, r.resolveType(mod, arg, at))
		}
		resolved := r.resolveStructName(mod, t.Name, at)
		return ast.StructType{Name: resolved, Args: ast.InternTypeArgs(args)}
	}

	return t
}

// resolveStructName qualifies a struct name as seen from mod.
func (r *ModuleResolver) resolveStructName(mod *module, name string, at ast.Node) string {
	if _, ok := mod.types[name]; ok {
		return strings.Join(append(append([]string{}, mod.namespace...), name), ".")
	}

	alias, local, qualified := strings.Cut(name, ".")
	if !qualified {
		return name
	}

	dependency, ok := mod.imports[alias]
	if !ok {
		return name
	}

	public, declared := dependency.types[local]
	display := strings.ReplaceAll(local, ".", "::")

	if !declared {
		dbg := debug.NewSourceLocationFromNode(mod.file, at)
		dbg.ThrowError(fmt.Sprintf("Module '%s' has no type '%s'", alias, display), true)
	}

	if !public {
		dbg := debug.NewSourceLocationFromNode(mod.file, at)
		dbg.ThrowError(
			fmt.Sprintf("Type '%s' is private to module '%s'", display, alias),
			true,
			debug.NewHint("Mark the struct with '@public' to use it from other modules", ""),
		)
	}

	return strings.Join(append(append([]string{}, dependency.namespace...), local), ".")
}

func setOf(names []string) map[string]bool {
	if len(names) == 0 {
		return nil
	}

	set := make(map[string]bool, len(names))
	for _, name := range names {
		set[name] = true
	}
	return set
}

// resolveCall maps a call path written in mod to the qualified path of the
// function it names. Unknown functions are left alone for the analyzer to
// report.
func (r *ModuleResolver) resolveCall(mod *module, path ast.Path) ast.Path {
	if _, ok := mod.declared[path.Plain()]; ok {
		return withNamespace(mod.namespace, path)
	}

	if len(path.Segments) < 2 {
		return path
	}

	dependency, ok := mod.imports[path.Segments[0].Value]
	if !ok {
		return path
	}

	local := ast.Path{Segments: path.Segments[1:], Loc: path.Loc}

	public, declared := dependency.declared[local.Plain()]
	if !declared {
		dbg := debug.NewSourceLocationFromNode(mod.file, &path)
		dbg.ThrowError(
			fmt.Sprintf("Module '%s' has no function '%s'", path.Segments[0].Value, strings.ReplaceAll(local.Plain(), ".", "::")),
			true,
		)
	}

	if !public {
		dbg := debug.NewSourceLocationFromNode(mod.file, &path)
		dbg.ThrowError(
			fmt.Sprintf("Function '%s' is private to module '%s'", strings.ReplaceAll(local.Plain(), ".", "::"), path.Segments[0].Value),
			true,
			debug.NewHint("Mark the function with '@public' to use it from other modules", ""),
		)
	}

	return withNamespace(dependency.namespace, local)
}

func withNamespace(namespace []string, path ast.Path) ast.Path {
	if len(namespace) == 0 {
		return path
	}

	segments := make([]ast.IdentifierLiteral, 0, len(namespace)+len(path.Segments))
	for _, segment := range namespace {
		segments = append(segments, ast.IdentifierLiteral{Value: segment, Loc: path.Loc})
	}
	segments = append(segments, path.Segments...)

	return ast.Path{Segments: segments, Loc: path.Loc}
}
