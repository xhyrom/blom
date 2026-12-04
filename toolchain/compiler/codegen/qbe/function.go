package qbe

import (
	"blom/ast"

	"github.com/xhyrom/blom/qbe/ir"
)

func (c *Codegen) compileFunction(declaration *ast.FunctionDeclaration) {
	c.Scopes.Append()

	var linkage ir.Linkage
	if declaration.HasAnnotation(ast.Public) {
		linkage = ir.NewLinkage(true)
	} else {
		linkage = ir.NewLinkage(false)
	}

	returnType := RemapAstType(declaration.Return)
	function := ir.Function{
		Linkage:    linkage,
		Name:       declaration.Path.Dotify(),
		Params:     make([]ir.TypedValue, len(declaration.Params)),
		ReturnType: returnType,
		Variadic:   declaration.Variadic,
		External:   declaration.HasAnnotation(ast.Native),
		Blocks:     make([]ir.Block, 0),
	}

	if declaration.HasAnnotation(ast.Native) {
		c.Scopes.Pop()
		return
	}

	function.AddBlock("start")

	for i, param := range declaration.Params {
		t := RemapAstType(param.Type)

		temp := c.createVariable(t, param.Name.Value)
		stmt := &ast.VariableDeclaration{
			Name: param.Name,
			Type: param.Type,
			Init: &ast.IdentifierLiteral{
				Value: param.Name.Value,
			},
		}

		c.compileStatement(stmt, &function, t, false)
		function.Params[i] = ir.NewTypedValue(t, temp)
	}

	for _, statement := range declaration.Block.Body {
		c.compileStatement(statement, &function, nil, false)
	}

	// Falling off the end of a function: void functions return implicitly,
	// main exits with 0. The analyzer guarantees every other function returns
	// on all paths, so anything left here is an unreachable join block.
	last := function.LastBlock()
	if !last.IsLastStatement(ir.Return) && !last.IsLastStatement(ir.Jump) {
		last.AddInstruction(ir.ReturnInstruction{Value: zeroValue(declaration.Return)})
	}

	c.Scopes.Pop()

	c.Module.SetFunctionByName(declaration.Path.Dotify(), function)
}

// zeroValue returns the zero constant of t, or nil for void.
func zeroValue(t ast.Type) ir.Value {
	if t == ast.Void {
		return nil
	}

	switch t {
	case ast.Float32:
		return ir.NewConstantValueWithPrefix("s_", 0.0)
	case ast.Float64:
		return ir.NewConstantValueWithPrefix("d_", 0.0)
	}

	return ir.NewConstantValue[int64](0)
}
