// Package qbe lowers a resolved, analyzed and mangled Blom program to QBE IL.
package qbe

import (
	"blom/ast"
	"blom/scope"
	"fmt"

	"github.com/xhyrom/blom/qbe/ir"
)

type Codegen struct {
	module    *ir.Module
	functions map[string]*ast.FunctionDeclaration // by symbol name
	structs   map[string]*ast.StructDeclaration   // by qualified name
	layouts   map[string]*layout
	strings   map[string]ir.Global // interned string literals

	// state of the function being compiled
	function *ast.FunctionDeclaration
	b        *ir.Builder
	allocs   []ir.Statement // stack slots, hoisted into the entry block
	scopes   *scope.Scopes[*variable]
	loops    []loop
}

type variable struct {
	slot ir.Value
	typ  ast.Type
}

type loop struct {
	continueLabel string
	breakLabel    string
}

func New() *Codegen {
	return &Codegen{
		module:    &ir.Module{},
		functions: make(map[string]*ast.FunctionDeclaration),
		structs:   make(map[string]*ast.StructDeclaration),
		layouts:   make(map[string]*layout),
		strings:   make(map[string]ir.Global),
	}
}

func (c *Codegen) Generate(program *ast.Program) {
	for _, node := range program.Body {
		switch node := node.(type) {
		case *ast.FunctionDeclaration:
			symbol := node.Path.Dotify()
			if _, exists := c.functions[symbol]; !exists || node.Block != nil {
				c.functions[symbol] = node
			}
		case *ast.StructDeclaration:
			c.structs[node.Path.Dotify()] = node
		}
	}

	for _, node := range program.Body {
		switch node := node.(type) {
		case *ast.FunctionDeclaration:
			if !node.HasAnnotation(ast.Native) {
				c.compileFunction(node)
			}
		case *ast.StructDeclaration:
			// emitted when used
		default:
			panic(unsupported(fmt.Sprintf("top-level %T", node), node))
		}
	}
}

func (c *Codegen) Emit() string {
	return c.module.String()
}

func (c *Codegen) compileFunction(declaration *ast.FunctionDeclaration) {
	fn := &ir.Function{
		Linkage: ir.Linkage{Export: declaration.HasAnnotation(ast.Public)},
		Name:    declaration.Path.Dotify(),
		Return:  c.abi(declaration.Return),
	}

	c.function = declaration
	c.b = ir.NewBuilder(fn)
	c.allocs = nil
	c.scopes = scope.NewScopes[*variable]()
	c.loops = nil

	entry := c.b.StartBlock("start")
	c.scopes.Append()

	for _, param := range declaration.Params {
		temp := c.b.Temp(param.Name.Value)
		fn.Params = append(fn.Params, ir.Param{Type: c.abi(param.Type), Name: temp})

		slot := c.local(param.Name.Value, param.Type)
		c.store(param.Type, temp, slot)
	}

	for _, statement := range declaration.Block.Body {
		c.statement(statement)
	}

	// Falling off the end: void functions return, main exits with 0. The
	// analyzer guarantees any other function has returned on every path.
	if !c.b.Terminated() {
		if declaration.Return == ast.Void {
			c.b.Ret(nil)
		} else {
			c.b.Ret(zero(declaration.Return))
		}
	}

	entry.Stmts = append(c.allocs, entry.Stmts...)
	c.scopes.Pop()

	c.module.AddFunction(fn)
}

// local reserves a stack slot for a variable of type t named name in the
// current scope.
func (c *Codegen) local(name string, t ast.Type) ir.Value {
	slot := c.slot(name+".addr", t)
	c.scopes.Set(name, &variable{slot: slot, typ: t})
	return slot
}

// slot reserves stack memory for a value of type t. Slots live in the entry
// block, so loops don't grow the stack.
func (c *Codegen) slot(hint string, t ast.Type) ir.Value {
	slot := c.b.Temp(hint)

	align := uint64(4)
	switch alignment := c.align(t); {
	case alignment > 8:
		align = 16
	case alignment > 4 || c.size(t) > 4:
		align = 8
	}

	c.allocs = append(c.allocs, ir.Statement{
		Dest:  &slot,
		Type:  ir.Long,
		Instr: ir.Alloc{Align: align, Size: ir.Int(int64(c.size(t)))},
	})

	return slot
}

// stringLiteral returns the address of a NUL-terminated copy of s.
func (c *Codegen) stringLiteral(s string) ir.Value {
	if global, ok := c.strings[s]; ok {
		return global
	}

	name := fmt.Sprintf("str.%d", len(c.strings))
	c.module.AddData(ir.NewStringData(name, s, true))

	global := ir.Global{Name: name}
	c.strings[s] = global
	return global
}
