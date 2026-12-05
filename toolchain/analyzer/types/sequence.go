package types

import (
	"blom/ast"
	"blom/debug"
	"fmt"
	"regexp"
)

// element returns the type of one element of t, and whether t is a sequence
// that can be indexed and iterated.
func element(t ast.Type) (ast.Type, bool) {
	switch t := t.(type) {
	case ast.TypeId:
		if t == ast.String {
			return ast.Char, true
		}
	case ast.ArrayType:
		return t.Element, true
	case ast.SliceType:
		return t.Element, true
	}

	return nil, false
}

func (a *TypeAnalyzer) expectIndex(node ast.Node) {
	t := a.analyzeExpression(node)
	if !isIntegral(t) {
		dbg := debug.NewSourceLocationFromNode(a.Source, node)
		dbg.ThrowError(fmt.Sprintf("An index must be an integer, but got '%s'", t), true)
	}
}

func (a *TypeAnalyzer) analyzeIndex(index *ast.Index) ast.Type {
	base := a.analyzeExpression(index.Base)
	a.expectIndex(index.Index)

	if pointer, ok := base.(ast.PointerType); ok {
		return pointer.Inner
	}

	if elementType, ok := element(base); ok {
		return elementType
	}

	dbg := debug.NewSourceLocationFromNode(a.Source, index)
	dbg.ThrowError(fmt.Sprintf("Type '%s' can't be indexed", base), true)
	return ast.Void
}

func (a *TypeAnalyzer) analyzeSlice(slice *ast.Slice) ast.Type {
	base := a.analyzeExpression(slice.Base)

	for _, bound := range []ast.Node{slice.Low, slice.High} {
		if bound != nil {
			a.expectIndex(bound)
		}
	}

	if base == ast.String {
		return ast.String
	}

	if pointer, ok := base.(ast.PointerType); ok {
		if slice.High == nil {
			dbg := debug.NewSourceLocationFromNode(a.Source, slice)
			dbg.ThrowError("Slicing a pointer needs an end, its length is unknown", true, debug.NewHint("Give the number of elements", "n"))
		}
		return ast.SliceType{Element: pointer.Inner}
	}

	if elementType, ok := element(base); ok {
		return ast.SliceType{Element: elementType}
	}

	dbg := debug.NewSourceLocationFromNode(a.Source, slice)
	dbg.ThrowError(fmt.Sprintf("Type '%s' can't be sliced", base), true)
	return ast.Void
}

func (a *TypeAnalyzer) analyzeForIn(loop *ast.ForIn) {
	a.Scopes.Append()
	defer a.Scopes.Pop()

	var valueType ast.Type

	if r, ok := loop.Iterable.(*ast.Range); ok {
		low := a.analyzeExpression(r.Low)
		high := a.analyzeExpression(r.High)

		for _, bound := range []struct {
			node ast.Node
			t    ast.Type
		}{{r.Low, low}, {r.High, high}} {
			if !isIntegral(bound.t) {
				dbg := debug.NewSourceLocationFromNode(a.Source, bound.node)
				dbg.ThrowError(fmt.Sprintf("Range bounds must be integers, but got '%s'", bound.t), true)
			}
		}

		valueType = a.binaryResult(r, 0, r.Low, low, r.High, high)
	} else {
		iterable := a.analyzeExpression(loop.Iterable)

		elementType, ok := element(iterable)
		if !ok {
			dbg := debug.NewSourceLocationFromNode(a.Source, loop.Iterable)
			dbg.ThrowError(
				fmt.Sprintf("Can't iterate over a value of type '%s'", iterable),
				true,
				debug.NewHint("Iterate over a range, a string, an array or a slice", ""),
			)
		}

		valueType = elementType
	}

	if loop.Index != nil {
		a.Scopes.Set(loop.Index.Value, &Variable{Type: ast.Int64})
	}
	a.Scopes.Set(loop.Value.Value, &Variable{Type: valueType})

	a.loopDepth++
	a.analyzeBlock(loop.Block)
	a.loopDepth--
}

var formatSpec = regexp.MustCompile(`^[-+ #0]*[0-9]*(\.[0-9]+)?[xXoe]?$`)

func (a *TypeAnalyzer) analyzeInterpolation(interpolated *ast.InterpolatedString) ast.Type {
	if !a.temporaries[interpolated] {
		dbg := debug.NewSourceLocationFromNode(a.Source, interpolated)
		dbg.ThrowError(
			"An interpolated string is temporary: it can only be passed directly to a function",
			true,
			debug.NewHint("Keep a copy with string::copy(\"...\") (and free it later)", ""),
		)
	}

	for _, part := range interpolated.Parts {
		argument, ok := part.(*ast.FormatArgument)
		if !ok {
			continue
		}

		t := a.analyzeExpression(argument.Value)
		if t == ast.Void || t.IsEntity() {
			dbg := debug.NewSourceLocationFromNode(a.Source, argument)
			dbg.ThrowError(fmt.Sprintf("A value of type '%s' can't be put into a string", t), true)
		}

		if !formatSpec.MatchString(argument.Spec) {
			dbg := debug.NewSourceLocationFromNode(a.Source, argument)
			dbg.ThrowError(
				fmt.Sprintf("Invalid format '%s'", argument.Spec),
				true,
				debug.NewHint("Formats look like {x:.2}, {x:5}, {x:-8}, {x:08x}", ""),
			)
		}
	}

	return ast.String
}

// builtinMethod types the methods the compiler provides on sequences:
// `len()` (an i64) and `ptr()` (a pointer to the first element).
func (a *TypeAnalyzer) builtinMethod(call *ast.MethodCall, receiver ast.Type, name string) (ast.Type, bool) {
	elementType, ok := element(receiver)
	if !ok || (name != "len" && name != "ptr") {
		return nil, false
	}

	if len(call.Args) != 0 {
		dbg := debug.NewSourceLocationFromNode(a.Source, call)
		dbg.ThrowError(fmt.Sprintf("'%s()' takes no arguments", name), true)
	}

	call.Builtin = name
	if name == "len" {
		return ast.Int64, true
	}

	if elementType == ast.Char {
		elementType = ast.UnsignedInt8
	}

	return ast.NewPointer(elementType), true
}

// analyzeArrayLiteral types `[a, b, c]` on its own: its element type is the
// common type of the elements (untyped literals adapt). In a typed context
// isAssignable checks the elements against the expected type instead.
func (a *TypeAnalyzer) analyzeArrayLiteral(literal *ast.ArrayLiteral) ast.Type {
	if len(literal.Elements) == 0 {
		dbg := debug.NewSourceLocationFromNode(a.Source, literal)
		dbg.ThrowError("Can't infer the type of an empty array", true, debug.NewHint("Declare the type, e.g. var xs: [0]i32;", ""))
	}

	var result ast.Type
	var resultNode ast.Node

	for _, node := range literal.Elements {
		t := a.analyzeExpression(node)
		if t == ast.Void {
			dbg := debug.NewSourceLocationFromNode(a.Source, node)
			dbg.ThrowError("An array element needs a value", true)
		}

		switch {
		case result == nil:
			result, resultNode = t, node
		case t.IsNumeric() && result.IsNumeric() && !t.IsPointer() && !result.IsPointer():
			result = a.binaryResult(node, 0, resultNode, result, node, t)
			if !isNumericLiteral(node) {
				resultNode = node
			}
		case !t.Equal(result) && !a.isAssignable(node, t, result):
			dbg := debug.NewSourceLocationFromNode(a.Source, node)
			dbg.ThrowError(fmt.Sprintf("Array elements must have one type, but got '%s' and '%s'", result, t), true)
		}
	}

	return ast.ArrayType{Element: result, Length: uint64(len(literal.Elements))}
}

// literalFits checks an array literal against an expected array or slice
// type, element by element.
func (a *TypeAnalyzer) literalFits(literal *ast.ArrayLiteral, to ast.Type) bool {
	var elementType ast.Type

	switch to := to.(type) {
	case ast.ArrayType:
		if to.Length != uint64(len(literal.Elements)) {
			return false
		}
		elementType = to.Element
	case ast.SliceType:
		elementType = to.Element
	default:
		return false
	}

	for _, node := range literal.Elements {
		if !a.isAssignable(node, a.analyzeExpression(node), elementType) {
			return false
		}
	}

	return true
}

// checkMain validates the signature of the entry point.
func (a *TypeAnalyzer) checkMain(function *ast.FunctionDeclaration) {
	params := function.Params

	switch {
	case len(params) == 0:
		return
	case len(params) == 1 && params[0].Type.Equal(ast.SliceType{Element: ast.String}):
		return
	case len(params) == 2 && params[0].Type.Equal(ast.Int32) && params[1].Type.Equal(ast.NewPointer(ast.CString)):
		return
	}

	dbg := debug.NewSourceLocationFromNode(a.Source, function)
	dbg.ThrowError(
		"'main' takes no parameters, the command line as 'args: []string', or C's 'argc: i32, argv: cstr*'",
		true,
	)
}
