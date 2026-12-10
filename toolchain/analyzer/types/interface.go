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
	// an interface value implements its own interface
	if t.Equal(iface) {
		return true
	}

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
		substitution := substitutionFor(iface, named, structType)

		for _, method := range iface.Methods {
			a.checkMethod(declaration, structType, named, method, substitution)
		}
	}
}

func (a *TypeAnalyzer) checkMethod(declaration *ast.StructDeclaration, structType ast.StructType, iface ast.StructType, method ast.InterfaceMethod, substitution ast.Substitution) {
	if a.findMethod(structType, method, substitution) != nil {
		return
	}

	wantParams, wantReturn := signatureOf(method, substitution)
	params := []string{fmt.Sprintf("self: %s", localTypeName(structType))}
	for i, param := range method.Params {
		params = append(params, fmt.Sprintf("%s: %s", param.Name.Value, wantParams[i]))
	}
	result := ""
	if wantReturn != ast.Void {
		result = fmt.Sprintf(" -> %s", wantReturn)
	}
	signature := fmt.Sprintf("fun %s::%s(%s)%s", localTypeName(structType), method.Name.Value, strings.Join(params, ", "), result)

	dbg := debug.NewSourceLocationFromNode(a.Source, declaration)
	dbg.ThrowError(
		fmt.Sprintf("'%s' declares '%s' but has no method '%s'", structType, iface, method.Name.Value),
		true,
		debug.NewHint("Add "+signature, ""),
	)
}

// signatureOf returns the parameter and return types of an interface method
// for concrete type arguments.
func signatureOf(method ast.InterfaceMethod, substitution ast.Substitution) ([]ast.Type, ast.Type) {
	params := make([]ast.Type, len(method.Params))
	for i, param := range method.Params {
		params[i] = substitution.Apply(param.Type)
	}
	return params, substitution.Apply(method.Return)
}

// findMethod returns the method of structType implementing an interface
// method, or nil.
func (a *TypeAnalyzer) findMethod(structType ast.StructType, method ast.InterfaceMethod, substitution ast.Substitution) *ast.FunctionDeclaration {
	wantParams, wantReturn := signatureOf(method, substitution)

	for _, candidate := range a.methodsOf(structType, method.Name.Value) {
		if len(candidate.Params) != len(wantParams)+1 || !candidate.Return.Equal(wantReturn) {
			continue
		}

		matches := true
		for i, want := range wantParams {
			matches = matches && candidate.Params[i+1].Type.Equal(want)
		}
		if matches {
			return candidate
		}
	}

	return nil
}

// substitutionFor binds an interface's type parameters (and Self).
func substitutionFor(iface *ast.InterfaceDeclaration, named ast.StructType, self ast.Type) ast.Substitution {
	substitution := bind(iface.TypeParams, named.Args.List())
	substitution["Self"] = self
	return substitution
}

// interfaceValue reports whether a value of type from can become a value of
// the interface type to: a pointer to a struct implementing it. It records
// the vtable codegen needs.
func (a *TypeAnalyzer) interfaceValue(from ast.Type, to ast.Type) bool {
	iface, named, isInterface := a.interfaceOf(to)
	if !isInterface {
		return false
	}

	pointer, ok := from.(ast.PointerType)
	if !ok {
		return false
	}
	structType, ok := pointer.Inner.(ast.StructType)
	if !ok || !a.conforms(structType, named) {
		return false
	}

	for _, vtable := range a.Program.Vtables {
		if vtable.Interface.Equal(named) && vtable.Type.Equal(structType) {
			return true
		}
	}

	substitution := substitutionFor(iface, named, structType)
	vtable := &ast.Vtable{Interface: named, Type: structType}
	for _, method := range iface.Methods {
		vtable.Methods = append(vtable.Methods, a.findMethod(structType, method, substitution))
	}
	a.Program.Vtables = append(a.Program.Vtables, vtable)

	return true
}

// dynamicCall types a method call on an interface value.
func (a *TypeAnalyzer) dynamicCall(call *ast.MethodCall, receiver ast.Type, name *ast.IdentifierLiteral) (ast.Type, bool) {
	iface, named, isInterface := a.interfaceOf(receiver)
	if !isInterface {
		return nil, false
	}

	for slot, method := range iface.Methods {
		if method.Name.Value != name.Value {
			continue
		}

		substitution := substitutionFor(iface, named, receiver)
		params, result := signatureOf(method, substitution)

		methodParams := make([]ast.Argument, len(method.Params))
		for i, param := range method.Params {
			methodParams[i] = param
			methodParams[i].Type = substitution.Apply(param.Type)
			if param.Default != nil {
				methodParams[i].Default = ast.Instantiate(param.Default, substitution)
			}
		}

		provided := make([]ast.Type, len(call.Args))
		for i, arg := range call.Args {
			if interpolated, ok := arg.(*ast.InterpolatedString); ok {
				a.temporaries[interpolated] = true
			}
			provided[i] = a.analyzeExpression(arg)
		}

		mapping := mapCallArguments(call.Args, call.ArgNames, methodParams, false, fmt.Sprintf("%s::%s", named, name.Value), fmt.Sprintf("%s::%s", named, name.Value))
		if mapping.failure != "" {
			dbg := debug.NewSourceLocationFromNode(a.Source, name)
			dbg.ThrowError(mapping.failure, true)
		}
		call.Args = mapping.args
		call.ArgNames = nil
		argTypes := a.analyzeMappedArguments(mapping, provided)

		for i, arg := range call.Args {
			if !a.isAssignable(arg, argTypes[i], params[i]) {
				dbg := debug.NewSourceLocationFromNode(a.Source, arg)
				if mapping.sources[i] < 0 {
					dbg.ThrowError(fmt.Sprintf("Default value of '%s' has type '%s', but the parameter is '%s'", methodParams[i].Name.Value, argTypes[i], params[i]), true)
				}
				dbg.ThrowError(fmt.Sprintf("'%s::%s' expects argument %d to be of type '%s', but got '%s'", named, name.Value, i+1, params[i], argTypes[i]), true)
			}
		}

		call.Dynamic = &ast.DynamicCall{Slot: slot, Params: params, Return: result}
		return result, true
	}

	dbg := debug.NewSourceLocationFromNode(a.Source, name)
	dbg.ThrowError(fmt.Sprintf("Interface '%s' has no method '%s'", named, name.Value), true)
	return nil, false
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

// conversionHints explains special conversions and literal range failures.
func (a *TypeAnalyzer) conversionHints(from ast.Type, to ast.Type, value ...ast.Node) []*debug.Hint {
	if len(value) > 0 && isNumericLiteral(value[0]) {
		if to.IsFloatingPoint() && !isFloatLiteral(value[0]) && !integerFloatLiteralFits(value[0], to) {
			return []*debug.Hint{debug.NewHint(
				fmt.Sprintf("Integer literal '%s' does not fit in '%s'", literalDescription(value[0]), to),
				"",
			)}
		}
		if fits, known := integerLiteralFits(value[0], to); known && !fits {
			return []*debug.Hint{debug.NewHint(
				fmt.Sprintf("Integer literal '%s' does not fit in '%s'", literalDescription(value[0]), to),
				"",
			)}
		}
	}

	_, named, isInterface := a.interfaceOf(to)
	structType, isStruct := from.(ast.StructType)
	if !isInterface || !isStruct || !a.conforms(structType, named) {
		return nil
	}

	return []*debug.Hint{debug.NewHint(
		"An interface value points to its struct: pass &value, or mem::boxed(value) for a copy on the heap",
		"",
	)}
}
