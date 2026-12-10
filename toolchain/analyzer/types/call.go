package types

import (
	"blom/ast"
	"blom/debug"
	"fmt"
	"strings"
)

func (a *TypeAnalyzer) analyzeCall(call ast.Call) ast.Type {
	switch call := call.(type) {
	case *ast.FunctionCall:
		return a.analyzeFunctionCall(call)
	case *ast.MethodCall:
		return a.analyzeMethodCall(call)
	case *ast.InfixCall:
		return a.analyzeInfixCall(call)
	}

	return nil
}

func (a *TypeAnalyzer) analyzeFunctionCall(call *ast.FunctionCall) ast.Type {
	name := call.Path.Dotify()

	// an enum variant: Shape::Circle(1.0), Some(5)
	if call.Variant != nil {
		return call.Variant.Type
	}
	if len(a.FunctionManager.GetAll(name)) == 0 && len(a.Templates.functions[call.Path.Plain()]) == 0 {
		if _, _, _, isVariant := a.variantOf(call.Path); isVariant && hasNamedArguments(call.ArgNames) {
			dbg := debug.NewSourceLocationAt(a.Source, call.Path.Loc)
			dbg.ThrowError("Enum variant constructors accept positional arguments only", true)
		}
		if ref, t, ok := a.constructVariant(call, call.Path, call.Args); ok {
			call.Variant = ref
			return t
		}
	}

	argTypes := make([]ast.Type, 0, len(call.Args))
	for _, arg := range call.Args {
		// interpolated strings may appear here: they live until the call ends
		if interpolated, ok := arg.(*ast.InterpolatedString); ok {
			a.temporaries[interpolated] = true
		}
		argTypes = append(argTypes, a.analyzeExpression(arg))
	}

	generic := false
	if len(a.FunctionManager.GetAll(name)) == 0 && len(a.Templates.functions[call.Path.Plain()]) > 0 {
		var resolved bool
		argTypes, resolved = a.resolveGenericCall(call, argTypes)
		if resolved {
			generic = true
			name = call.Path.Dotify()
		}
	}

	function, exists := a.FunctionManager.Get(name, argTypes)
	if hasNamedArguments(call.ArgNames) {
		exists = false // exact lookup is positional; map candidates by name first
	}
	if !exists {
		overloads := a.FunctionManager.GetAll(name)
		if len(overloads) == 1 {
			// a single candidate gets precise argument errors below
			function = overloads[0]
		} else {
			function = a.pickOverload(overloads, call.Args, call.ArgNames, argTypes)
		}
	}

	if function == nil {
		overloads := a.FunctionManager.GetAll(name)
		dbg := debug.NewSourceLocationAt(a.Source, call.Path.Loc)

		if len(overloads) == 0 {
			dbg.ThrowError(fmt.Sprintf("Unknown function '%s'", displayName(name)), true)
		}

		candidates := make([]string, len(overloads))
		for i, overload := range overloads {
			candidates[i] = "  " + formatFunctionSignature(overload)
		}

		dbg.ThrowError(
			fmt.Sprintf(
				"No overload of '%s' accepts (%s). Candidates:\n%s",
				displayName(name),
				formatTypeList(argTypes),
				strings.Join(candidates, "\n"),
			),
			true,
		)
		return ast.Void
	}

	if !generic {
		mapping := mapCallArguments(call.Args, call.ArgNames, function.Params, function.Variadic, displayName(function.Path.Dotify()), formatFunctionSignature(function))
		if mapping.failure != "" {
			dbg := debug.NewSourceLocationAt(a.Source, call.Path.Loc)
			dbg.ThrowError(mapping.failure, true)
		}
		call.Args = mapping.args
		call.ArgNames = nil
		argTypes = a.analyzeMappedArguments(mapping, argTypes)
	}

	a.Context.FunctionCalls[call] = function

	for i, param := range function.Params {
		if !a.isAssignable(call.Args[i], argTypes[i], param.Type) {
			dbg := debug.NewSourceLocationFromNode(a.Source, call.Args[i])
			dbg.ThrowError(
				fmt.Sprintf(
					"Function '%s' expects argument %d to be of type '%s', but got '%s'",
					formatFunctionSignature(function),
					i+1,
					param.Type,
					argTypes[i],
				),
				true,
				a.conversionHints(argTypes[i], param.Type, call.Args[i])...,
			)
		}
	}

	for i := len(function.Params); i < len(call.Args); i++ {
		a.checkVariadicArgument(call.Args[i], argTypes[i])
	}

	return function.Return
}

// checkVariadicArgument rejects values C's variadic functions can't take.
func (a *TypeAnalyzer) checkVariadicArgument(arg ast.Node, t ast.Type) {
	if _, literal := arg.(*ast.StringLiteral); literal {
		return // passed as a cstr
	}

	if t == ast.String {
		dbg := debug.NewSourceLocationFromNode(a.Source, arg)
		dbg.ThrowError(
			"A string can't be passed to a C variadic function",
			true,
			debug.NewHint("Use interpolation instead: io::println(\"... {value} ...\"), or pass s.len() as i32 and s.ptr() to a %.*s format", ""),
		)
	}

	if t.IsEntity() {
		dbg := debug.NewSourceLocationFromNode(a.Source, arg)
		dbg.ThrowError(fmt.Sprintf("A '%s' can't be passed to a C variadic function", t), true)
	}
}

func (a *TypeAnalyzer) analyzeInfixCall(call *ast.InfixCall) ast.Type {
	result := a.analyzeFunctionCall(call.FunctionCall)

	function := a.Context.FunctionCalls[call.FunctionCall]
	if !function.HasAnnotation(ast.Infix) {
		name := displayName(call.FunctionCall.Path.Dotify())
		dbg := debug.NewSourceLocationAt(a.Source, call.Loc)
		dbg.ThrowError(
			fmt.Sprintf("'%s' is not an infix function", name),
			true,
			debug.NewHint(fmt.Sprintf("Declare it as 'fun @infix %s(left: T, right: U)' to call it between its arguments, or add a missing ';'", name), ""),
		)
	}

	return result
}

// pickOverload returns the first overload that accepts the arguments after
// implicit conversions, or nil.
func (a *TypeAnalyzer) pickOverload(overloads []*ast.FunctionDeclaration, args []ast.Node, names []*ast.IdentifierLiteral, argTypes []ast.Type) *ast.FunctionDeclaration {
	// Naming an argument must not change which overload wins. Preserve the
	// exact-match pass before considering conversions and omitted defaults.
	for _, exactOnly := range []bool{true, false} {
		for _, overload := range overloads {
			mapping := mapCallArguments(args, names, overload.Params, overload.Variadic, displayName(overload.Path.Dotify()), formatFunctionSignature(overload))
			if mapping.failure != "" {
				continue
			}

			provided := providedTypes(mapping, argTypes)
			matches := true
			for i, param := range overload.Params {
				if mapping.sources[i] < 0 {
					if exactOnly {
						matches = false
						break
					}
					continue // the candidate's default satisfies this parameter
				}

				if exactOnly {
					matches = matches && param.Type.Equal(provided[i])
				} else {
					matches = matches && a.isAssignable(mapping.args[i], provided[i], param.Type)
				}
				if !matches {
					break
				}
			}

			if matches {
				return overload
			}
		}
	}

	return nil
}

func displayName(name string) string {
	return strings.ReplaceAll(name, ".", "::")
}

func formatTypeList(types []ast.Type) string {
	typeNames := make([]string, len(types))
	for i, t := range types {
		typeNames[i] = t.String()
	}

	return strings.Join(typeNames, ", ")
}

func formatFunctionSignature(fn *ast.FunctionDeclaration) string {
	return fmt.Sprintf("%s(%s)", displayName(fn.Path.Dotify()), formatTypeList(getArgumentTypes(fn)))
}

func getArgumentTypes(fn *ast.FunctionDeclaration) []ast.Type {
	types := make([]ast.Type, len(fn.Params))
	for i, param := range fn.Params {
		types[i] = param.Type
	}
	return types
}
