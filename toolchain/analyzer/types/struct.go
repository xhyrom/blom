package types

import (
	"blom/analyzer/manager"
	"blom/ast"
	"blom/debug"
	"blom/tokens"
	"fmt"
	"strings"
)

func (a *TypeAnalyzer) analyzeStructDeclaration(declaration *ast.StructDeclaration) {
	defer a.checkImplementations(declaration)

	for _, variant := range declaration.Variants {
		for _, field := range variant.Fields {
			a.validateType(field, &variant.Name)
			if field.Equal(declaration.Type()) {
				dbg := debug.NewSourceLocationFromNode(a.Source, &variant.Name)
				dbg.ThrowError(
					fmt.Sprintf("Enum '%s' cannot contain itself", declaration.Type()),
					true,
					debug.NewHint("Store a pointer instead", "*"),
				)
			}
		}
	}

	for _, field := range declaration.Fields {
		a.validateType(field.Type, &field.Name)

		if field.Type.Equal(declaration.Type()) {
			dbg := debug.NewSourceLocationFromNode(a.Source, &field.Name)
			dbg.ThrowError(
				fmt.Sprintf("Struct '%s' cannot contain itself", declaration.Type()),
				true,
				debug.NewHint("Store a pointer instead", "*"),
			)
		}
	}
}

// validateType reports struct types that are not declared.
func (a *TypeAnalyzer) validateType(t ast.Type, at ast.Node) {
	switch t := t.(type) {
	case ast.PointerType:
		a.validateType(t.Inner, at)
	case ast.ArrayType:
		a.validateType(t.Element, at)
	case ast.SliceType:
		a.validateType(t.Element, at)
	case ast.StructType:
		for _, arg := range t.Args.List() {
			a.validateType(arg, at)
		}
		if _, isInterface := a.interfaces[t.Name]; isInterface {
			a.expectInterface(t, at)
			return
		}
		if _, ok := a.lookupStruct(t, at); !ok {
			dbg := debug.NewSourceLocationFromNode(a.Source, at)
			dbg.ThrowError(fmt.Sprintf("Unknown type '%s'", t), true)
		}
	}
}

func (a *TypeAnalyzer) structOf(t ast.StructType, at ast.Node) *ast.StructDeclaration {
	declaration, ok := a.lookupStruct(t, at)
	if !ok {
		dbg := debug.NewSourceLocationFromNode(a.Source, at)
		dbg.ThrowError(fmt.Sprintf("Unknown type '%s'", t), true)
	}

	return declaration
}

func (a *TypeAnalyzer) analyzeStructLiteral(literal *ast.StructLiteral) ast.Type {
	declaration := a.structOf(literal.Type, literal)
	if declaration.IsEnum() {
		dbg := debug.NewSourceLocationFromNode(a.Source, literal)
		dbg.ThrowError(
			fmt.Sprintf("'%s' is an enum: construct one of its variants", literal.Type),
			true,
			debug.NewHint("Its variants: "+variantNames(declaration), ""),
		)
	}

	for _, field := range literal.Fields {
		declared, _, exists := declaration.Field(field.Name.Value)
		if !exists {
			dbg := debug.NewSourceLocationFromNode(a.Source, &field.Name)
			dbg.ThrowError(
				fmt.Sprintf("Struct '%s' has no field '%s'", literal.Type, field.Name.Value),
				true,
				debug.NewHint("Available fields: "+fieldNames(declaration), ""),
			)
		}

		valueType := a.analyzeExpression(field.Value)
		if !a.isAssignable(field.Value, valueType, declared.Type) {
			dbg := debug.NewSourceLocationFromNode(a.Source, field.Value)
			dbg.ThrowError(
				fmt.Sprintf("Field '%s' of '%s' is '%s', but got '%s'", field.Name.Value, literal.Type, declared.Type, valueType),
				true,
			)
		}
	}

	return literal.Type
}

// analyzeField types `base.member`; a pointer to a struct is dereferenced
// automatically.
func (a *TypeAnalyzer) analyzeField(field *ast.Field) ast.Type {
	baseType := a.analyzeExpression(field.Base)
	member := field.Member.(*ast.IdentifierLiteral)

	structType, ok := manager.Receiver(baseType).(ast.StructType)
	if !ok {
		dbg := debug.NewSourceLocationFromNode(a.Source, member)
		dbg.ThrowError(fmt.Sprintf("Type '%s' has no field '%s'", baseType, member.Value), true)
	}

	declaration := a.structOf(structType, field)

	declared, _, exists := declaration.Field(member.Value)
	if !exists {
		dbg := debug.NewSourceLocationFromNode(a.Source, member)
		dbg.ThrowError(
			fmt.Sprintf("Struct '%s' has no field '%s'", structType, member.Value),
			true,
			debug.NewHint("Available fields: "+fieldNames(declaration), ""),
		)
	}

	return declared.Type
}

// analyzeMethodCall resolves `receiver.name(args)` to a call of the method
// with the receiver as `self`, taking its address or dereferencing it as the
// method's `self` parameter requires.
func (a *TypeAnalyzer) analyzeMethodCall(call *ast.MethodCall) ast.Type {
	if call.Resolved != nil {
		return a.analyzeFunctionCall(call.Resolved)
	}
	if call.Builtin == "variant" {
		return ast.Int32
	}

	callee := call.Callee.(*ast.Field)
	receiver := callee.Base
	name := callee.Member.(*ast.IdentifierLiteral)

	receiverType := a.analyzeExpression(receiver)

	if builtin, ok := a.builtinMethod(call, receiverType, name.Value); ok {
		return builtin
	}

	if result, ok := a.dynamicCall(call, receiverType, name); ok {
		return result
	}

	methods := a.StructManager.Methods(receiverType, name.Value)
	if len(methods) == 0 {
		methods = a.genericMethods(receiverType, name.Value, name)
	}

	if len(methods) == 0 {
		if structType, ok := manager.Receiver(receiverType).(ast.StructType); ok {
			if declaration, ok := a.StructManager.Get(structType); ok {
				if _, _, isField := declaration.Field(name.Value); isField {
					dbg := debug.NewSourceLocationFromNode(a.Source, name)
					dbg.ThrowError(fmt.Sprintf("'%s' is a field of '%s', not a method", name.Value, structType), true)
				}
			}
		}

		dbg := debug.NewSourceLocationFromNode(a.Source, name)
		dbg.ThrowError(
			fmt.Sprintf("Type '%s' has no method '%s'", manager.Receiver(receiverType), name.Value),
			true,
			debug.NewHint(fmt.Sprintf("Declare it as 'fun %s::%s(self: %s, ...)'", localTypeName(manager.Receiver(receiverType)), name.Value, manager.Receiver(receiverType)), ""),
		)
	}

	// every overload of a method agrees on how self is passed
	self := methods[0].Params[0].Type
	argument := receiver

	switch {
	case self.IsPointer() && !receiverType.IsPointer():
		if !isAddressable(receiver) {
			dbg := debug.NewSourceLocationFromNode(a.Source, receiver)
			dbg.ThrowError(
				fmt.Sprintf("Method '%s' takes a pointer to its receiver, which is a temporary value", name.Value),
				true,
				debug.NewHint("Store the value in a variable first", ""),
			)
		}

		if identifier, variable := a.rootVariable(receiver); identifier != nil && !variable.Mutable {
			dbg := debug.NewSourceLocationFromNode(a.Source, receiver)
			dbg.ThrowError(
				fmt.Sprintf("Method '%s' can change its receiver, but '%s' is immutable", name.Value, identifier.Value),
				true,
				debug.NewHint("Declare the variable with 'var'", ""),
			)
		}

		argument = &ast.UnaryExpression{Operator: tokens.Ampersand, Operand: receiver, Loc: receiver.Location()}
	case !self.IsPointer() && receiverType.IsPointer():
		argument = &ast.UnaryExpression{Operator: tokens.Asterisk, Operand: receiver, Loc: receiver.Location()}
	}

	call.Resolved = &ast.FunctionCall{
		Path:     ast.Path{Segments: methods[0].Path.Segments, Loc: name.Loc},
		Args:     append([]ast.Node{argument}, call.Args...),
		ArgNames: append([]*ast.IdentifierLiteral{nil}, call.ArgNames...),
		Loc:      call.Loc,
	}

	return a.analyzeFunctionCall(call.Resolved)
}

// rootVariable returns the variable a chain of field accesses on struct
// values starts from (`v` in `v.a.b`), or nil when it goes through a pointer.
func (a *TypeAnalyzer) rootVariable(node ast.Node) (*ast.IdentifierLiteral, *Variable) {
	switch node := node.(type) {
	case *ast.IdentifierLiteral:
		if variable, ok := a.Scopes.GetValue(node.Value); ok {
			return node, variable
		}
	case *ast.GroupedExpression:
		return a.rootVariable(node.Expression)
	case *ast.Field:
		identifier, variable := a.rootVariable(node.Base)
		if variable != nil && variable.Type.IsPointer() && node.Base == ast.Node(identifier) {
			// p.x writes through the pointer, not to p
			return nil, nil
		}
		return identifier, variable
	}

	return nil, nil
}

func fieldNames(declaration *ast.StructDeclaration) string {
	names := make([]string, len(declaration.Fields))
	for i, field := range declaration.Fields {
		names[i] = field.Name.Value
	}

	return strings.Join(names, ", ")
}

func localTypeName(t ast.Type) string {
	name := t.String()
	if index := strings.LastIndex(name, "::"); index >= 0 {
		return name[index+2:]
	}

	return name
}
