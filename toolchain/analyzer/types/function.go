package types

import (
	"blom/ast"
	"blom/debug"
	"blom/tokens"
	"fmt"
)

func (a *TypeAnalyzer) analyzeFunctionDeclaration(function *ast.FunctionDeclaration) {
	if function.HasAnnotation(ast.Native) {
		a.analyzeDefaultParameters(function.Params)
		return
	}

	a.Scopes.Append()
	defer a.Scopes.Pop()

	previous := a.currentFunction
	a.currentFunction = function
	defer func() { a.currentFunction = previous }()

	for _, param := range function.Params {
		a.validateType(param.Type, &param.Name)
		a.Scopes.Set(param.Name.Value, &Variable{Type: param.Type, Mutable: true})
	}
	a.validateType(function.Return, function)

	a.analyzeDefaultParameters(function.Params)

	if isMain(function) {
		a.checkMain(function)
	}

	for _, statement := range function.Block.Body {
		a.analyzeStatement(statement)
	}
	// Structural tails retain statement semantics in function bodies. Ordinary
	// expression tails remain non-implicit and are not analyzed here.
	switch value := function.Block.Value.(type) {
	case *ast.If, *ast.Match, *ast.Block:
		a.analyzeStatement(value)
	}

	if function.Return != ast.Void && !isMain(function) && !alwaysReturns(function.Block) {
		dbg := debug.NewSourceLocationFromNode(a.Source, function)
		dbg.ThrowError(
			fmt.Sprintf(
				"Function '%s' must return a value of type '%s' on every path",
				function.Path.Dotify(),
				function.Return,
			),
			true,
			debug.NewHint("Add a return statement at the end of the function, or declare it as '-> void'", ""),
		)
	}
}

func (a *TypeAnalyzer) analyzeReturn(ret *ast.Return) {
	if a.deferDepth > 0 {
		dbg := debug.NewSourceLocationFromNode(a.Source, ret)
		dbg.ThrowError("return statement cannot be used inside a deferred body", true)
		return
	}

	function := a.currentFunction
	if function == nil {
		dbg := debug.NewSourceLocationFromNode(a.Source, ret)
		dbg.ThrowError("Return statement outside of a function", true)
		return
	}

	name := function.Path.Dotify()

	if ret.Value == nil {
		// `return;` in main exits with 0
		if function.Return != ast.Void && !isMain(function) {
			dbg := debug.NewSourceLocationFromNode(a.Source, ret)
			dbg.ThrowError(
				fmt.Sprintf("Function '%s' must return a value of type '%s'", name, function.Return),
				true,
			)
		}

		return
	}

	returnType := a.analyzeExpression(ret.Value)

	if function.Return == ast.Void {
		dbg := debug.NewSourceLocationFromNode(a.Source, ret.Value)
		dbg.ThrowError(
			fmt.Sprintf("Function '%s' is declared as 'void' but returns '%s'", name, returnType),
			true,
			debug.NewHint("Remove the returned value, or declare a return type", ""),
		)
	}

	if !a.isAssignable(ret.Value, returnType, function.Return) {
		dbg := debug.NewSourceLocationFromNode(a.Source, ret.Value)
		dbg.ThrowError(
			fmt.Sprintf(
				"Function '%s' returns '%s', but is declared to return '%s'",
				name,
				returnType,
				function.Return,
			),
			true,
			a.conversionHints(returnType, function.Return, ret.Value)...,
		)
	}
}

func isMain(function *ast.FunctionDeclaration) bool {
	return function.Path.Dotify() == "main"
}

func isNumericLiteral(node ast.Node) bool {
	switch node := node.(type) {
	case *ast.IntLiteral, *ast.FloatLiteral:
		return true
	case *ast.UnaryExpression:
		return node.Operator != tokens.Ampersand && node.Operator != tokens.Asterisk && isNumericLiteral(node.Operand)
	case *ast.GroupedExpression:
		return isNumericLiteral(node.Expression)
	}

	return false
}

// isFloatLiteral reports whether a numeric literal has a fractional form.
func isFloatLiteral(node ast.Node) bool {
	switch node := node.(type) {
	case *ast.FloatLiteral:
		return true
	case *ast.UnaryExpression:
		return isFloatLiteral(node.Operand)
	case *ast.GroupedExpression:
		return isFloatLiteral(node.Expression)
	}

	return false
}

// alwaysReturns reports whether every control-flow path through node ends in
// a return statement (or never finishes, like `while true {}`).
func alwaysReturns(node ast.Node) bool {
	switch node := node.(type) {
	case *ast.Return:
		return true
	case *ast.Block:
		if node == nil {
			return false
		}

		for _, statement := range node.Body {
			if alwaysReturns(statement) {
				return true
			}
		}

		return alwaysReturns(node.Value)
	case *ast.If:
		return node.Else != nil && alwaysReturns(node.Then) && alwaysReturns(node.Else)
	case *ast.Match:
		// a match handles every value, so it returns when every arm does
		for _, arm := range node.Arms {
			if !alwaysReturns(arm.Body) {
				return false
			}
		}
		return true
	case *ast.WhileLoop:
		literal, ok := node.Condition.(*ast.BooleanLiteral)
		return ok && literal.Value && !breaksOut(node.Block)
	}

	return false
}

// breaksOut reports whether block contains a `break` for its own loop (one
// that is not inside a nested loop).
func breaksOut(block *ast.Block) bool {
	found := false

	ast.Inspect(block, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.Break:
			found = true
		case *ast.WhileLoop, *ast.ForIn:
			return false
		}

		return !found
	})

	return found
}

// analyzeDefaultParameters validates defaults in a fresh scope, including
// native declarations and non-generic interface methods. Generic defaults
// are checked again after type substitution.
func (a *TypeAnalyzer) analyzeDefaultParameters(params []ast.Argument) {
	a.withIsolatedScopes(func() {
		for _, param := range params {
			if param.Default == nil {
				continue
			}
			if interpolated, ok := param.Default.(*ast.InterpolatedString); ok {
				a.temporaries[interpolated] = true
			}
			defaultType := a.analyzeExpression(param.Default)
			if !a.isAssignable(param.Default, defaultType, param.Type) {
				dbg := debug.NewSourceLocationFromNode(a.Source, param.Default)
				dbg.ThrowError(
					fmt.Sprintf("Default value of '%s' has type '%s', but the parameter is '%s'", param.Name.Value, defaultType, param.Type),
					true,
				)
			}
		}
	})
}
