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
	// names are items imported by name (`import std/list::List`), by their
	// local name; globs are modules imported with ::*.
	names map[string]importedName
	globs []*module
	// reexports are the items of `import @public` imports, offered to the
	// importers of this module
	reexports     map[string]importedName
	reexportGlobs []*module
}

type importedName struct {
	module *module
	name   string
}

// exports reports whether mod has a public function or type called name
// (or a public function under it, like `List::new` for `List`).
func (mod *module) exports(name string) bool {
	if public, ok := mod.declared[name]; ok && public {
		return true
	}
	if public, ok := mod.types[name]; ok && public {
		return true
	}
	// a public function under the name, like `i64::max` for `i64`
	for declared, public := range mod.declared {
		if public && strings.HasPrefix(declared, name+".") {
			return true
		}
	}
	return false
}

// find returns the module declaring the public item name offers (itself,
// or through re-exports) and the item's name there.
func (mod *module) find(name string) (*module, string, bool) {
	return mod.findFrom(name, 0)
}

func (mod *module) findFrom(name string, depth int) (*module, string, bool) {
	if depth > 32 {
		return nil, "", false // a cycle of re-exports
	}

	if mod.exports(name) {
		return mod, name, true
	}

	if item, ok := mod.reexports[name]; ok {
		return item.module.findFrom(item.name, depth+1)
	}

	for _, glob := range mod.reexportGlobs {
		if found, local, ok := glob.findFrom(name, depth+1); ok {
			return found, local, true
		}
	}

	return nil, "", false
}

// imported finds what a name used in mod refers to among its imported items.
func (mod *module) imported(name string) (*module, string, bool) {
	if item, ok := mod.names[name]; ok {
		return item.module, item.name, true
	}

	for _, glob := range mod.globs {
		if found, local, ok := glob.find(name); ok {
			return found, local, true
		}
	}

	return nil, "", false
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
		names:     make(map[string]importedName),
		reexports: make(map[string]importedName),
	}
	r.modules[abs] = mod

	for _, node := range program.Body {
		switch node := node.(type) {
		case *ast.FunctionDeclaration:
			key := node.Path.Plain()
			mod.declared[key] = mod.declared[key] || node.HasAnnotation(ast.Public)
		case *ast.StructDeclaration:
			mod.types[node.Path.Plain()] = node.HasAnnotation(ast.Public)
		case *ast.InterfaceDeclaration:
			mod.types[node.Path.Plain()] = node.HasAnnotation(ast.Public)
		}
	}

	imports := []*ast.Import{}
	for _, node := range program.Body {
		if imp, ok := node.(*ast.Import); ok {
			imports = append(imports, imp)
		}
	}
	if prelude := r.prelude(abs); prelude != nil {
		imports = append(imports, prelude)
	}

	for _, imp := range imports {

		dependency, err := r.loadImport(file, imp)
		if err != nil {
			return nil, err
		}

		if imp.Glob {
			mod.globs = append(mod.globs, dependency)
			if imp.Public {
				mod.reexportGlobs = append(mod.reexportGlobs, dependency)
			}
			continue
		}

		if len(imp.Items) > 0 {
			r.importItems(file, mod, dependency, imp)
			continue
		}

		if imp.Public {
			dbg := debug.NewSourceLocationFromNode(file, imp)
			dbg.ThrowError(
				"Only imported items can be re-exported",
				true,
				debug.NewHint("Name them, or re-export everything with ::*", "::*"),
			)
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

// prelude returns the import every module gets implicitly
// (`import std/prelude::*;`), or nil for the files the prelude is made of
// and when there is no standard library.
func (r *ModuleResolver) prelude(file string) *ast.Import {
	if r.StandardLibPath == "" {
		return nil
	}

	std, err := filepath.Abs(r.StandardLibPath)
	if err != nil {
		return nil
	}

	if _, err := os.Stat(filepath.Join(std, "prelude.blom")); err != nil {
		return nil
	}

	for _, part := range []string{"prelude", "option", "result"} {
		if file == filepath.Join(std, part+".blom") {
			return nil
		}
	}

	return &ast.Import{Path: "std/prelude", Glob: true}
}

// importItems makes the named public items of dependency usable directly.
func (r *ModuleResolver) importItems(file string, mod *module, dependency *module, imp *ast.Import) {
	module := imp.Path[strings.LastIndex(imp.Path, "/")+1:]

	for _, item := range imp.Items {
		dbg := debug.NewSourceLocationAt(file, item.Loc)

		target, name, found := dependency.find(item.Name)
		if !found {
			_, function := dependency.declared[item.Name]
			_, structure := dependency.types[item.Name]
			if function || structure {
				dbg.ThrowError(
					fmt.Sprintf("'%s' is private to module '%s'", item.Name, module),
					true,
					debug.NewHint("Mark it with '@public' to import it", ""),
				)
			}
			dbg.ThrowError(fmt.Sprintf("Module '%s' has no item '%s'", module, item.Name), true)
		}

		imported := importedName{module: target, name: name}
		if previous, exists := mod.names[item.LocalName()]; exists && previous != imported {
			dbg.ThrowError(
				fmt.Sprintf("'%s' is already imported from another module", item.LocalName()),
				true,
				debug.NewHint("Rename one of them", " as other"),
			)
		}

		mod.names[item.LocalName()] = imported
		if imp.Public {
			mod.reexports[item.LocalName()] = imported
		}
	}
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
			for i := range node.Bounds {
				node.Bounds[i] = r.resolveType(mod, node.Bounds[i], node)
			}
			for i := range node.Implements {
				node.Implements[i] = r.resolveType(mod, node.Implements[i], node)
			}
			for i := range node.Variants {
				for j := range node.Variants[i].Fields {
					node.Variants[i].Fields[j] = r.resolveType(mod, node.Variants[i].Fields[j], node)
				}
			}
			r.params = nil
		case *ast.InterfaceDeclaration:
			r.params = setOf(node.TypeParams)
			node.Path = withNamespace(mod.namespace, node.Path)
			for i := range node.Methods {
				method := &node.Methods[i]
				for j := range method.Params {
					method.Params[j].Type = r.resolveType(mod, method.Params[j].Type, node)
					if method.Params[j].Default != nil {
						r.qualifyExpressions(mod, method.Params[j].Default)
					}
				}
				method.Return = r.resolveType(mod, method.Return, node)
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
		if fn.Params[i].Default != nil {
			r.qualifyExpressions(mod, fn.Params[i].Default)
		}
	}
	for i := range fn.Bounds {
		fn.Bounds[i] = r.resolveType(mod, fn.Bounds[i], fn)
	}
	fn.Return = r.resolveType(mod, fn.Return, fn)

	if fn.Block != nil {
		r.qualifyExpressions(mod, fn.Block)
	}
}

// qualifyExpressions resolves module names and types inside an expression.
func (r *ModuleResolver) qualifyExpressions(mod *module, root ast.Node) {
	ast.Inspect(root, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.Path:
			// a unit enum variant: Direction::North
			node.Segments = r.resolveTypePrefix(mod, *node, node).Segments
			r.resolveSegmentArgs(mod, node, node)
		case *ast.FunctionCall:
			before := node.Path.Plain()
			node.Path = r.resolveCall(mod, node.Path)
			if node.Path.Plain() == before {
				// not a function: maybe an enum variant, Shape::Circle(1.0)
				node.Path = r.resolveTypePrefix(mod, node.Path, node)
			}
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

	if dependency, local, ok := mod.imported(name); ok {
		if _, isType := dependency.types[local]; isType {
			return strings.Join(append(append([]string{}, dependency.namespace...), local), ".")
		}
	}

	alias, local, qualified := strings.Cut(name, ".")
	if !qualified {
		return name
	}

	dependency, ok := mod.imports[alias]
	if !ok {
		return name
	}

	// a type re-exported by the module
	if _, declared := dependency.types[local]; !declared {
		if target, found, ok := dependency.find(local); ok && target != dependency {
			if _, isType := target.types[found]; isType {
				dependency, local = target, found
			}
		}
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

	// a function or type imported by name: `max(...)`, `List<i32>::new()`
	if dependency, name, ok := mod.imported(path.Segments[0].Value); ok {
		segments := append([]ast.IdentifierLiteral{}, path.Segments...)
		segments[0].Value = name
		local := ast.Path{Segments: segments, Loc: path.Loc}

		if public, declared := dependency.declared[local.Plain()]; declared {
			if !public {
				dbg := debug.NewSourceLocationFromNode(mod.file, &path)
				dbg.ThrowError(fmt.Sprintf("Function '%s' is private", strings.ReplaceAll(local.Plain(), ".", "::")), true)
			}
			return withNamespace(dependency.namespace, local)
		}
	}

	if len(path.Segments) < 2 {
		return path
	}

	dependency, ok := mod.imports[path.Segments[0].Value]
	if !ok {
		return path
	}

	local := ast.Path{Segments: path.Segments[1:], Loc: path.Loc}

	// `collections::List<i32>::new()` where collections re-exports List
	if _, declared := dependency.declared[local.Plain()]; !declared {
		if target, name, ok := dependency.find(local.Segments[0].Value); ok && target != dependency {
			segments := append([]ast.IdentifierLiteral{}, local.Segments...)
			segments[0].Value = name
			local = ast.Path{Segments: segments, Loc: path.Loc}
			dependency = target
		}
	}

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

// resolveTypePrefix qualifies the type in a path naming an enum variant
// (`Shape::Circle`, `Option<i32>::None`) when the path isn't a function.
func (r *ModuleResolver) resolveTypePrefix(mod *module, path ast.Path, at ast.Node) ast.Path {
	if len(path.Segments) < 2 {
		return path
	}

	if _, declared := mod.declared[path.Plain()]; declared {
		return path
	}

	typePath := ast.Path{Segments: path.Segments[:len(path.Segments)-1]}
	name := typePath.Plain()
	resolved := r.resolveStructName(mod, name, at)

	_, local := mod.types[name]
	if resolved == name && !local {
		return path
	}

	typeSegment := path.Segments[len(path.Segments)-2]
	var segments []ast.IdentifierLiteral
	for i, part := range strings.Split(resolved, ".") {
		segment := ast.IdentifierLiteral{Value: part, Loc: typeSegment.Loc}
		if i == len(strings.Split(resolved, "."))-1 {
			segment.TypeArgs = typeSegment.TypeArgs
		}
		segments = append(segments, segment)
	}
	segments = append(segments, path.Segments[len(path.Segments)-1])

	return ast.Path{Segments: segments, Loc: path.Loc}
}

// resolveSegmentArgs resolves the type arguments written in a path.
func (r *ModuleResolver) resolveSegmentArgs(mod *module, path *ast.Path, at ast.Node) {
	for i := range path.Segments {
		for j, arg := range path.Segments[i].TypeArgs {
			path.Segments[i].TypeArgs[j] = r.resolveType(mod, arg, at)
		}
	}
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
