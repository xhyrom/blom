package types

import (
	"blom/ast"
	"blom/scope"
	"fmt"
)

// argumentMapping is a call's arguments in declaration order. sources maps
// each normalized argument back to the caller's expression, or to -1 for a
// default expression inserted by the analyzer.
type argumentMapping struct {
	args    []ast.Node
	sources []int
	failure string
}

func hasNamedArguments(names []*ast.IdentifierLiteral) bool {
	for _, name := range names {
		if name != nil {
			return true
		}
	}
	return false
}

// mapCallArguments maps positional and named arguments onto parameters and
// fills omitted defaults. It does not analyze default expressions: overload
// selection must not evaluate or instantiate losing candidates.
func mapCallArguments(args []ast.Node, names []*ast.IdentifierLiteral, params []ast.Argument, variadic bool, functionName string, signature string) argumentMapping {
	mapped := argumentMapping{}
	if hasNamedArguments(names) && variadic {
		mapped.failure = "Variadic functions accept positional arguments only"
		return mapped
	}

	mapped.args = make([]ast.Node, len(params))
	mapped.sources = make([]int, len(params))
	for i := range mapped.sources {
		mapped.sources[i] = -2 // unassigned
	}

	nextPositional := 0
	for i, arg := range args {
		var name *ast.IdentifierLiteral
		if i < len(names) {
			name = names[i]
		}

		if name == nil {
			if nextPositional < len(params) {
				mapped.args[nextPositional] = arg
				mapped.sources[nextPositional] = i
				nextPositional++
				continue
			}

			if variadic {
				mapped.args = append(mapped.args, arg)
				mapped.sources = append(mapped.sources, i)
				continue
			}

			mapped.failure = fmt.Sprintf("Function '%s' expects %d arguments, but got %d", signature, len(params), len(args))
			return mapped
		}

		if name.Value == "self" {
			mapped.failure = "The receiver 'self' cannot be passed as a named argument"
			return mapped
		}

		target := -1
		for j, param := range params {
			if param.Name.Value == name.Value {
				target = j
				break
			}
		}
		if target < 0 {
			mapped.failure = fmt.Sprintf("Function '%s' has no parameter named '%s'", functionName, name.Value)
			return mapped
		}
		if mapped.sources[target] != -2 {
			mapped.failure = fmt.Sprintf("Named argument '%s' is passed more than once", name.Value)
			return mapped
		}

		mapped.args[target] = arg
		mapped.sources[target] = i
		if target == nextPositional {
			nextPositional++
		}
	}

	for i, param := range params {
		if mapped.sources[i] != -2 {
			continue
		}
		if param.Default == nil {
			if mapped.failure == "" {
				mapped.failure = fmt.Sprintf("Function '%s' is missing required argument '%s'", functionName, param.Name.Value)
			}
			continue
		}

		// Every call gets an independent expression tree: analysis records
		// types, resolved calls and interpolation lifetimes on the nodes.
		mapped.args[i] = ast.Instantiate(param.Default, ast.Substitution{})
		mapped.sources[i] = -1
	}

	return mapped
}

// withIsolatedScopes hides caller and declaration parameters. Defaults are
// resolved against declarations, never captured from the call site's locals.
func (a *TypeAnalyzer) withIsolatedScopes(run func()) {
	outer := a.Scopes
	a.Scopes = scope.NewScopes[*Variable]()
	defer func() { a.Scopes = outer }()
	run()
}

// analyzeMappedArguments reuses the source argument types and analyzes only
// the default expressions inserted into the call.
func (a *TypeAnalyzer) analyzeMappedArguments(mapping argumentMapping, provided []ast.Type) []ast.Type {
	types := providedTypes(mapping, provided)
	a.withIsolatedScopes(func() {
		for i, source := range mapping.sources {
			if source >= 0 {
				continue
			}

			if interpolated, ok := mapping.args[i].(*ast.InterpolatedString); ok {
				a.temporaries[interpolated] = true
			}
			types[i] = a.analyzeExpression(mapping.args[i])
		}
	})
	return types
}

// providedTypes maps the caller's types through a candidate's argument
// positions without analyzing any defaults.
func providedTypes(mapping argumentMapping, source []ast.Type) []ast.Type {
	types := make([]ast.Type, len(mapping.args))
	for i, index := range mapping.sources {
		if index >= 0 {
			types[i] = source[index]
		}
	}
	return types
}
