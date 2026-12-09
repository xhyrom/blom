// Package qbe lowers a resolved, analyzed and mangled Blom program to QBE IL.
package qbe

import (
	"blom/ast"
	"blom/scope"
	"fmt"

	"github.com/xhyrom/blom/qbe/ir"
)

type Codegen struct {
	// ShortSymbols shortens long aggregate type names, for qbe before 1.3
	ShortSymbols bool

	module    *ir.Module
	functions map[string]*ast.FunctionDeclaration // by symbol name
	structs   map[string]*ast.StructDeclaration   // by qualified name
	layouts   map[string]*layout
	strings   map[string]ir.Global // interned string literals
	views     map[string]bool      // emitted string values of literals
	runtime   map[string]bool      // emitted runtime helpers
	fat       *ir.Aggregate        // the {ptr, len} aggregate

	// heap buffers of interpolated strings, freed after the call using them
	temporaries []ir.Value

	vtables       []*ast.Vtable
	vtableGlobals map[*ast.Vtable]ir.Global

	// state of the function being compiled
	function *ast.FunctionDeclaration
	b        *ir.Builder
	allocs   []ir.Statement // stack slots, hoisted into the entry block
	scopes   *scope.Scopes[*variable]
	loops    []loop
	defers   []deferFrame
}

type variable struct {
	slot ir.Value
	typ  ast.Type
}

type loop struct {
	continueLabel string
	breakLabel    string
	deferDepth    int
}

func New() *Codegen {
	return &Codegen{
		module:    &ir.Module{},
		functions: make(map[string]*ast.FunctionDeclaration),
		structs:   make(map[string]*ast.StructDeclaration),
		layouts:   make(map[string]*layout),
		strings:   make(map[string]ir.Global),
		views:     make(map[string]bool),
		runtime:   make(map[string]bool),

		vtableGlobals: make(map[*ast.Vtable]ir.Global),
	}
}

func (c *Codegen) Generate(program *ast.Program) {
	interfaceNames = program.Interfaces
	enumNames = make(map[string]bool)
	c.vtables = program.Vtables

	for _, node := range program.Body {
		switch node := node.(type) {
		case *ast.FunctionDeclaration:
			symbol := node.Path.Dotify()
			if _, exists := c.functions[symbol]; !exists || node.Block != nil {
				c.functions[symbol] = node
			}
		case *ast.StructDeclaration:
			c.structs[node.Path.Dotify()] = node
			if node.IsEnum() {
				enumNames[node.Path.Dotify()] = true
			}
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

	// `main(args: []string)` sits behind a C main that builds the slice
	if fn.Name == "main" && len(declaration.Params) == 1 {
		fn.Name = "blom.main"
		fn.Linkage.Export = false
		c.mainWrapper(declaration)
	}

	c.function = declaration
	c.b = ir.NewBuilder(fn)
	c.allocs = nil
	c.scopes = scope.NewScopes[*variable]()
	c.loops = nil
	c.defers = nil

	entry := c.b.StartBlock("start")
	c.scopes.Append()
	c.pushDeferFrame()

	for _, param := range declaration.Params {
		temp := c.b.Temp(param.Name.Value)
		fn.Params = append(fn.Params, ir.Param{Type: c.abi(param.Type), Name: temp})

		slot := c.local(param.Name.Value, param.Type)
		c.store(param.Type, temp, slot)
	}

	for _, statement := range declaration.Block.Body {
		if c.b.Terminated() {
			break
		}
		c.statement(statement)
	}
	// Function bodies evaluate structural tails as statements and discard their
	// results. Ordinary expression tails remain non-implicit and unevaluated.
	if !c.b.Terminated() {
		switch value := declaration.Block.Value.(type) {
		case *ast.If, *ast.Match, *ast.Block:
			c.statement(value)
		}
	}

	frame := c.popDeferFrame()

	// Falling off the end: void functions return, main exits with 0. The
	// analyzer guarantees any other function has returned on every path.
	if !c.b.Terminated() {
		c.emitDeferFrame(frame)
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

// cstrLiteral returns the address of the NUL-terminated bytes of s.
func (c *Codegen) cstrLiteral(s string) ir.Value {
	if global, ok := c.strings[s]; ok {
		return global
	}

	name := fmt.Sprintf("str.%d", len(c.strings))
	c.module.AddData(ir.NewStringData(name, s, true))

	global := ir.Global{Name: name}
	c.strings[s] = global
	return global
}

// stringLiteral returns the address of a static string value {ptr, len}
// viewing the bytes of s; literals cost nothing at runtime.
func (c *Codegen) stringLiteral(s string) ir.Value {
	bytes := c.cstrLiteral(s).(ir.Global)
	name := bytes.Name + ".view"

	if !c.views[name] {
		c.views[name] = true
		c.module.AddData(&ir.Data{
			Name:  name,
			Align: 8,
			Items: []ir.DataItem{
				ir.DataValues{Type: ir.Long, Values: []ir.DataValue{ir.DataSymbol{Name: bytes.Name}}},
				ir.DataValues{Type: ir.Long, Values: []ir.DataValue{ir.Int(len(s))}},
			},
		})
	}

	return ir.Global{Name: name}
}

// mainWrapper emits the C entry point for `main(args: []string)`: it turns
// argc/argv into a slice of strings and calls the Blom main.
func (c *Codegen) mainWrapper(declaration *ast.FunctionDeclaration) {
	fn := &ir.Function{Linkage: ir.Linkage{Export: true}, Name: "main", Return: ir.Word}
	b := ir.NewBuilder(fn)

	argc, argv := b.Temp("argc"), b.Temp("argv")
	fn.Params = []ir.Param{{Type: ir.Word, Name: argc}, {Type: ir.Long, Name: argv}}

	b.StartBlock("start")
	count := b.Convert(ir.ExtSW, ir.Long, argc)
	strings, _ := b.Call(ir.Long, ir.Global{Name: "malloc"}, []ir.Arg{{Type: ir.Long, Value: b.Binary(ir.Long, ir.Mul, count, ir.Int(16))}}, ir.NotVariadic)
	index := b.Alloc(8, 8)
	b.Store(ir.Long, ir.Int(0), index)

	cond, body, end := b.Label("cond"), b.Label("body"), b.Label("end")
	b.Jmp(cond)

	b.StartBlock(cond)
	i := b.Load(ir.Long, index)
	b.Jnz(b.Compare(ir.Long, ir.Slt, i, count), body, end)

	b.StartBlock(body)
	argument := b.Load(ir.Long, b.Binary(ir.Long, ir.Add, argv, b.Binary(ir.Long, ir.Mul, i, ir.Int(8))))
	length, _ := b.Call(ir.Long, ir.Global{Name: "strlen"}, []ir.Arg{{Type: ir.Long, Value: argument}}, ir.NotVariadic)
	element := b.Binary(ir.Long, ir.Add, strings, b.Binary(ir.Long, ir.Mul, i, ir.Int(16)))
	b.Store(ir.Long, argument, element)
	b.Store(ir.Long, length, b.Binary(ir.Long, ir.Add, element, ir.Int(8)))
	b.Store(ir.Long, b.Binary(ir.Long, ir.Add, i, ir.Int(1)), index)
	b.Jmp(cond)

	b.StartBlock(end)
	slice := b.Alloc(16, 8)
	b.Store(ir.Long, strings, slice)
	b.Store(ir.Long, count, b.Binary(ir.Long, ir.Add, slice, ir.Int(8)))
	result, _ := b.Call(c.abi(declaration.Return), ir.Global{Name: "blom.main"}, []ir.Arg{{Type: c.fatType(), Value: slice}}, ir.NotVariadic)
	b.Ret(result)

	c.module.AddFunction(fn)
}
