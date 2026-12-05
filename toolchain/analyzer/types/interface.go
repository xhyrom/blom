package types

import (
	"blom/ast"
	"blom/debug"
	"fmt"
	"strings"
)

// Interfaces name methods a type must have; they constrain the type
// parameters of generics (`fun max<T : Comparable<T>>`). A struct declares
// the interfaces it implements (`struct Version : Comparable<Version>`) and
// the compiler checks it has their methods. Primitives and string implement
// the built-in Equatable, Comparable and Hashable by themselves.

// self stands for the implementing type in the built-in interfaces.
var self = ast.StructType{Name: "Self"}

func builtinInterfaces() map[string]*ast.InterfaceDeclaration {
	method := func(name string, ret ast.Type, params ...ast.Argument) ast.InterfaceMethod {
		return ast.InterfaceMethod{Name: ast.IdentifierLiteral{Value: name}, Params: params, Return: ret}
	}
	other := func(t ast.Type) ast.Argument {
		return ast.Argument{Name: ast.IdentifierLiteral{Value: "other"}, Type: t}
	}
	declare := func(name string, params []string, methods ...ast.InterfaceMethod) *ast.InterfaceDeclaration {
		return &ast.InterfaceDeclaration{
			Path:       ast.Path{Segments: []ast.IdentifierLiteral{{Value: name}}},
			TypeParams: params,
			Methods:    methods,
		}
	}

	t := ast.StructType{Name: "T"}
	return map[string]*ast.InterfaceDeclaration{
		// `==` and `!=`
		"Equatable": declare("Equatable", []string{"T"}, method("equals", ast.Boolean, other(t))),
		// `<`, `<=`, `>`, `>=`: negative, zero or positive
		"Comparable": declare("Comparable", []string{"T"}, method("compare", ast.Int32, other(t))),
		// keys of Map and Set: a hash, and equality to tell keys apart
		"Hashable": declare("Hashable", nil, method("hash", ast.UnsignedInt64), method("equals", ast.Boolean, other(self))),
	}
}

// registerInterfaces collects the interface declarations of the program.
func (a *TypeAnalyzer) registerInterfaces() {
	for _, node := range a.Program.Body {
		declaration, ok := node.(*ast.InterfaceDeclaration)
		if !ok {
			continue
		}

		name := declaration.Path.Plain()
		if _, exists := a.interfaces[name]; exists {
			dbg := debug.NewSourceLocationFromNode(a.Source, declaration)
			dbg.ThrowError(fmt.Sprintf("Interface '%s' has already been declared", displayName(name)), true)
		}
		a.interfaces[name] = declaration
	}
}

func (a *TypeAnalyzer) interfaceOf(t ast.Type) (*ast.InterfaceDeclaration, ast.StructType, bool) {
	named, ok := t.(ast.StructType)
	if !ok {
		return nil, ast.StructType{}, false
	}

	declaration, ok := a.interfaces[named.Name]
	return declaration, named, ok
}

// expectInterface reports bounds and implemented types that aren't
// interfaces, or have the wrong number of type arguments.
func (a *TypeAnalyzer) expectInterface(t ast.Type, at ast.Node) (*ast.InterfaceDeclaration, ast.StructType) {
	declaration, named, ok := a.interfaceOf(t)
	if !ok {
		dbg := debug.NewSourceLocationFromNode(a.Source, at)
		dbg.ThrowError(fmt.Sprintf("'%s' is not an interface", t), true)
	}

	if len(named.Args.List()) != len(declaration.TypeParams) {
		dbg := debug.NewSourceLocationFromNode(a.Source, at)
		dbg.ThrowError(
			fmt.Sprintf("Interface '%s' takes %d type arguments, but got %d", displayName(named.Name), len(declaration.TypeParams), len(named.Args.List())),
			true,
			debug.NewHint(fmt.Sprintf("Write %s<%s>", displayName(named.Name), strings.Join(declaration.TypeParams, ", ")), ""),
		)
	}

	return declaration, named
}

// conforms reports whether t implements the interface.
func (a *TypeAnalyzer) conforms(t ast.Type, iface ast.StructType) bool {
	if structType, ok := t.(ast.StructType); ok {
		declaration, found := a.lookupStruct(structType, nil)
		if !found {
			return false
		}
		for _, implemented := range declaration.Implements {
			if implemented.Equal(iface) {
				return true
			}
		}
		return false
	}

	// the built-in interfaces of primitives and strings
	args := iface.Args.List()
	same := len(args) == 1 && args[0].Equal(t)
	scalar := !t.IsPointer() && (t.IsNumeric() || t == ast.Char || t == ast.Boolean)

	switch iface.Name {
	case "Equatable":
		return same && (scalar || t == ast.String || t.IsPointer())
	case "Comparable":
		return same && (scalar && t != ast.Boolean || t == ast.String)
	case "Hashable":
		return (scalar && !t.IsFloatingPoint()) || t == ast.String
	}

	return false
}

// checkImplementations verifies that a struct has the methods of the
// interfaces it declares.
func (a *TypeAnalyzer) checkImplementations(declaration *ast.StructDeclaration) {
	structType := declaration.Type()

	for _, implemented := range declaration.Implements {
		iface, named := a.expectInterface(implemented, declaration)
		substitution := bind(iface.TypeParams, named.Args.List())
		substitution["Self"] = structType

		for _, method := range iface.Methods {
			a.checkMethod(declaration, structType, named, method, substitution)
		}
	}
}

func (a *TypeAnalyzer) checkMethod(declaration *ast.StructDeclaration, structType ast.StructType, iface ast.StructType, method ast.InterfaceMethod, substitution ast.Substitution) {
	wantParams := make([]ast.Type, len(method.Params))
	for i, param := range method.Params {
		wantParams[i] = substitution.Apply(param.Type)
	}
	wantReturn := substitution.Apply(method.Return)

	signature := func() string {
		params := []string{fmt.Sprintf("self: %s", localTypeName(structType))}
		for i, param := range method.Params {
			params = append(params, fmt.Sprintf("%s: %s", param.Name.Value, wantParams[i]))
		}
		result := ""
		if wantReturn != ast.Void {
			result = fmt.Sprintf(" -> %s", wantReturn)
		}
		return fmt.Sprintf("fun %s::%s(%s)%s", localTypeName(structType), method.Name.Value, strings.Join(params, ", "), result)
	}

	for _, candidate := range a.methodsOf(structType, method.Name.Value) {
		if len(candidate.Params) != len(wantParams)+1 || !candidate.Return.Equal(wantReturn) {
			continue
		}

		matches := true
		for i, want := range wantParams {
			matches = matches && candidate.Params[i+1].Type.Equal(want)
		}
		if matches {
			return
		}
	}

	dbg := debug.NewSourceLocationFromNode(a.Source, declaration)
	dbg.ThrowError(
		fmt.Sprintf("'%s' declares '%s' but has no method '%s'", structType, iface, method.Name.Value),
		true,
		debug.NewHint("Add "+signature(), ""),
	)
}

// checkBounds verifies that the type arguments of a generic implement the
// interfaces its parameters require.
func (a *TypeAnalyzer) checkBounds(owner string, params []string, bounds []ast.Type, args []ast.Type, at ast.Node) {
	if len(bounds) == 0 {
		return
	}

	substitution := bind(params, args)
	for i, bound := range bounds {
		if bound == nil || i >= len(args) {
			continue
		}

		_, named := a.expectInterface(substitution.Apply(bound), at)
		if a.conforms(args[i], named) {
			continue
		}

		hint := fmt.Sprintf("Declare it on the struct: struct %s : %s", localTypeName(args[i]), named)
		if _, isStruct := args[i].(ast.StructType); !isStruct {
			hint = fmt.Sprintf("'%s' can't implement interfaces; use a struct", args[i])
		}

		dbg := debug.NewSourceLocationFromNode(a.Source, at)
		dbg.ThrowError(
			fmt.Sprintf("'%s' doesn't implement '%s', which '%s' of '%s' requires", args[i], named, params[i], displayName(owner)),
			true,
			debug.NewHint(hint, ""),
		)
	}
}
