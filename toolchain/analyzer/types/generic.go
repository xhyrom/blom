package types

import (
	"blom/analyzer/manager"
	"blom/ast"
	"blom/debug"
	"fmt"
	"path/filepath"
	"strings"
)

// Generics are templates: a generic struct or function is never analyzed
// itself. Using it with concrete types (List<i32>, max<i64>) creates an
// instance, a copy with the type parameters substituted, which is appended
// to the program and analyzed, mangled and compiled like any other code.

// Templates holds the program's generic declarations.
type Templates struct {
	structs   map[string]*ast.StructDeclaration
	functions map[string][]*ast.FunctionDeclaration // by plain path
	instances map[string]*ast.FunctionDeclaration   // by instance path
	// origins say where each instance was first needed
	origins map[ast.Node]string
}

func NewTemplates() *Templates {
	return &Templates{
		structs:   make(map[string]*ast.StructDeclaration),
		functions: make(map[string][]*ast.FunctionDeclaration),
		instances: make(map[string]*ast.FunctionDeclaration),
		origins:   make(map[ast.Node]string),
	}
}

func (t *Templates) AddStruct(declaration *ast.StructDeclaration) {
	t.structs[declaration.Path.Plain()] = declaration
}

func (t *Templates) AddFunction(declaration *ast.FunctionDeclaration) {
	key := declaration.Path.Plain()
	t.functions[key] = append(t.functions[key], declaration)
}

// IsStruct reports whether name is a generic struct.
func (t *Templates) IsStruct(name string) bool {
	_, ok := t.structs[name]
	return ok
}

// lookupStruct returns the declaration of t, instantiating generic structs.
func (a *TypeAnalyzer) lookupStruct(t ast.StructType, at ast.Node) (*ast.StructDeclaration, bool) {
	if declaration, ok := a.StructManager.Get(t); ok {
		return declaration, true
	}

	template, generic := a.Templates.structs[t.Name]
	if !generic {
		return nil, false
	}

	args := t.Args.List()
	if len(args) != len(template.TypeParams) {
		dbg := debug.NewSourceLocationFromNode(a.Source, at)
		if len(args) == 0 {
			dbg.ThrowError(
				fmt.Sprintf("'%s' is generic: it needs type arguments", t),
				true,
				debug.NewHint(fmt.Sprintf("Write %s<%s>", t, strings.Join(template.TypeParams, ", ")), ""),
			)
		}
		dbg.ThrowError(fmt.Sprintf("'%s' takes %d type arguments, but got %d", t.Name, len(template.TypeParams), len(args)), true)
	}

	if at == nil {
		at = template
	}
	a.checkBounds(template.Path.Plain(), template.TypeParams, template.Bounds, args, at)

	instance := ast.Instantiate(template, bind(template.TypeParams, args))
	instance.TypeParams = nil
	instance.Bounds = nil
	instance.Path.Segments[len(instance.Path.Segments)-1].TypeArgs = args

	a.StructManager.Register(instance)
	a.Program.Body = append(a.Program.Body, instance)
	a.Templates.origins[instance] = fmt.Sprintf("in %s, used at %s", t, a.where(at))

	return instance, true
}

func bind(params []string, args []ast.Type) ast.Substitution {
	substitution := make(ast.Substitution, len(params))
	for i, param := range params {
		substitution[param] = args[i]
	}
	return substitution
}

// instantiateFunction creates (once) the instance of a generic function for
// the given type arguments (owner's first, then its own).
func (a *TypeAnalyzer) instantiateFunction(template *ast.FunctionDeclaration, args []ast.Type, at ast.Node) *ast.FunctionDeclaration {
	path := ast.Path{Segments: append([]ast.IdentifierLiteral{}, template.Path.Segments...), Loc: template.Path.Loc}
	last := len(path.Segments) - 1

	if template.OwnerParams > 0 {
		path.Segments[last-1].TypeArgs = args[:template.OwnerParams]
	}
	if own := args[template.OwnerParams:]; len(own) > 0 {
		path.Segments[last].TypeArgs = own
	}

	key := path.Dotify()
	if instance, ok := a.Templates.instances[key]; ok {
		return instance
	}

	instance := ast.Instantiate(template, bind(template.TypeParams, args))
	instance.TypeParams = nil
	instance.Bounds = nil
	instance.OwnerParams = 0
	instance.Path = path

	a.Templates.instances[key] = instance
	a.FunctionManager.Register(instance)
	a.StructManager.RegisterMethod(instance)
	a.Program.Body = append(a.Program.Body, instance)
	a.Templates.origins[instance] = fmt.Sprintf("in %s, used at %s", displayName(key), a.where(at))

	return instance
}

// where formats the location of node for notes.
func (a *TypeAnalyzer) where(node ast.Node) string {
	loc := node.Location()
	file := loc.File
	if file == "" {
		file = a.Source
	}
	return fmt.Sprintf("%s:%d:%d", filepath.Base(file), loc.Row, loc.Column)
}

// enterInstance notes the instance being checked in error messages.
func (a *TypeAnalyzer) enterInstance(node ast.Node) func() {
	origin, ok := a.Templates.origins[node]
	if !ok {
		return func() {}
	}

	debug.PushContext(origin)
	return debug.PopContext
}

// resolveGenericCall rewrites a call of a generic function to its instance,
// inferring missing type arguments from the arguments. It returns false
// when the call doesn't name a generic function.
func (a *TypeAnalyzer) resolveGenericCall(call *ast.FunctionCall, argTypes []ast.Type) ([]ast.Type, bool) {
	templates := a.Templates.functions[call.Path.Plain()]
	if len(templates) == 0 {
		return nil, false
	}

	segments := call.Path.Segments
	var ownerArgs, ownArgs []ast.Type
	if len(segments) >= 2 {
		ownerArgs = segments[len(segments)-2].TypeArgs
	}
	ownArgs = segments[len(segments)-1].TypeArgs

	var failure string
	for _, template := range templates {
		if template.OwnerParams > 0 && len(ownerArgs) != template.OwnerParams {
			failure = fmt.Sprintf("'%s' needs the type arguments of its type, e.g. %s<%s>::%s",
				displayName(template.Path.Plain()), segments[len(segments)-2].Value,
				strings.Join(template.TypeParams[:template.OwnerParams], ", "), segments[len(segments)-1].Value)
			continue
		}

		mapping := mapCallArguments(call.Args, call.ArgNames, template.Params, template.Variadic, displayName(template.Path.Dotify()), formatFunctionSignature(template))
		if mapping.failure != "" {
			failure = mapping.failure
			continue
		}
		provided := providedTypes(mapping, argTypes)

		own := template.TypeParams[template.OwnerParams:]
		args := append(append([]ast.Type{}, ownerArgs...), ownArgs...)

		if len(ownArgs) == 0 && len(own) > 0 {
			inferred, ok := a.infer(template, ownerArgs, provided, mapping.args)
			if !ok {
				failure = fmt.Sprintf("Can't infer the type arguments of '%s' from the arguments; write them out: %s<%s>(...)",
					displayName(template.Path.Plain()), segments[len(segments)-1].Value, strings.Join(own, ", "))
				continue
			}
			args = inferred
		} else if len(ownArgs) != len(own) {
			failure = fmt.Sprintf("'%s' takes %d type arguments, but got %d", displayName(template.Path.Plain()), len(own), len(ownArgs))
			continue
		}

		for _, arg := range args {
			a.validateType(arg, call)
		}

		// errors about type arguments point at the name of the type or
		// function in the call
		at := ast.Node(&call.Path.Segments[0])

		// the type the function belongs to first (its bounds, on this line)
		if template.OwnerParams > 0 {
			owner := template.Path.Segments[:len(template.Path.Segments)-1]
			ownerPath := ast.Path{Segments: owner}
			a.lookupStruct(ast.StructType{Name: ownerPath.Plain(), Args: ast.InternTypeArgs(args[:template.OwnerParams])}, at)
		}
		a.checkBounds(template.Path.Plain(), template.TypeParams, template.Bounds, args, at)

		instance := a.instantiateFunction(template, args, call)
		final := mapCallArguments(call.Args, call.ArgNames, instance.Params, instance.Variadic, displayName(instance.Path.Dotify()), formatFunctionSignature(instance))
		if final.failure != "" {
			panic("generic argument mapping changed during instantiation: " + final.failure)
		}

		call.Path = ast.Path{Segments: instance.Path.Segments, Loc: call.Path.Loc}
		call.Args = final.args
		call.ArgNames = nil
		return a.analyzeMappedArguments(final, argTypes), true
	}

	dbg := debug.NewSourceLocationAt(a.Source, call.Path.Loc)
	dbg.ThrowError(failure, true)
	return nil, false
}

// infer finds the type arguments of template from the argument types.
func (a *TypeAnalyzer) infer(template *ast.FunctionDeclaration, ownerArgs []ast.Type, argTypes []ast.Type, args []ast.Node) ([]ast.Type, bool) {
	own := template.TypeParams[template.OwnerParams:]
	params := setOfNames(own)
	bound := make(ast.Substitution)
	owner := bind(template.TypeParams[:template.OwnerParams], ownerArgs)

	fromLiteral := make(map[string]bool)
	for i, param := range template.Params {
		if i >= len(argTypes) {
			break
		}
		if argTypes[i] == nil {
			continue // an omitted default never infers a type argument
		}
		unify(owner.Apply(param.Type), argTypes[i], params, bound, fromLiteral, isNumericLiteral(args[i]))
	}

	result := append([]ast.Type{}, ownerArgs...)
	for _, name := range own {
		t, ok := bound[name]
		if !ok {
			return nil, false
		}
		result = append(result, t)
	}

	return result, true
}

// unify binds the type parameters in pattern to match actual.
//
// Untyped literals give way: a typed argument replaces a binding made by a
// literal, and between literals the wider type wins (`max(4, 7.5)` is f64).
func unify(pattern ast.Type, actual ast.Type, params map[string]bool, bound ast.Substitution, fromLiteral map[string]bool, literal bool) {
	switch pattern := pattern.(type) {
	case ast.StructType:
		if params[pattern.Name] && pattern.Args == nil {
			existing, ok := bound[pattern.Name]
			wider := ok && existing.IsNumeric() && actual.IsNumeric() && !existing.IsPointer() && !actual.IsPointer() && actual.Weight() > existing.Weight()

			switch {
			case !ok, fromLiteral[pattern.Name] && !literal:
				bound[pattern.Name] = actual
				fromLiteral[pattern.Name] = literal
			case literal && !fromLiteral[pattern.Name]:
				// the literal adapts to the typed arguments
			case wider:
				bound[pattern.Name] = actual
			}
			return
		}

		if other, ok := actual.(ast.StructType); ok && other.Name == pattern.Name {
			for i, arg := range pattern.Args.List() {
				if i < len(other.Args.List()) {
					unify(arg, other.Args.List()[i], params, bound, fromLiteral, false)
				}
			}
		}
	case ast.PointerType:
		if other, ok := actual.(ast.PointerType); ok {
			unify(pattern.Inner, other.Inner, params, bound, fromLiteral, false)
		}
	case ast.SliceType:
		switch other := actual.(type) {
		case ast.SliceType:
			unify(pattern.Element, other.Element, params, bound, fromLiteral, false)
		case ast.ArrayType:
			unify(pattern.Element, other.Element, params, bound, fromLiteral, false)
		}
	case ast.ArrayType:
		if other, ok := actual.(ast.ArrayType); ok {
			unify(pattern.Element, other.Element, params, bound, fromLiteral, false)
		}
	}
}

// genericMethods instantiates the methods called name of a generic struct
// instance.
func (a *TypeAnalyzer) genericMethods(receiver ast.Type, name string, at ast.Node) []*ast.FunctionDeclaration {
	structType, ok := manager.Receiver(receiver).(ast.StructType)
	if !ok || !structType.IsGeneric() {
		return nil
	}

	for _, template := range a.Templates.functions[structType.Name+"."+name] {
		if template.OwnerParams == len(structType.Args.List()) && len(template.TypeParams) == template.OwnerParams &&
			len(template.Params) > 0 && template.Params[0].Name.Value == "self" {
			a.instantiateFunction(template, structType.Args.List(), at)
		}
	}

	return a.StructManager.Methods(receiver, name)
}

func setOfNames(names []string) map[string]bool {
	set := make(map[string]bool, len(names))
	for _, name := range names {
		set[name] = true
	}
	return set
}
