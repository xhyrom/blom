package qbe

import (
	"blom/ast"
	"fmt"

	"github.com/xhyrom/blom/qbe/ir"
)

// vtable returns the static table of the methods structType implements for
// the interface: one pointer per interface method, to a thunk taking the
// data pointer as the receiver.
func (c *Codegen) vtable(iface ast.StructType, structType ast.StructType) ir.Value {
	var table *ast.Vtable
	for _, candidate := range c.vtables {
		if candidate.Interface.Equal(iface) && candidate.Type.Equal(structType) {
			table = candidate
		}
	}
	if table == nil {
		panic(fmt.Sprintf("codegen: no vtable of %s for %s (this is a compiler bug)", iface, structType))
	}

	if global, ok := c.vtableGlobals[table]; ok {
		return global
	}

	name := fmt.Sprintf("vtable.%d", len(c.vtableGlobals))
	global := ir.Global{Name: name}
	c.vtableGlobals[table] = global

	values := make([]ir.DataValue, len(table.Methods))
	for i, method := range table.Methods {
		values[i] = ir.DataSymbol{Name: c.thunk(name, i, method)}
	}

	c.module.AddData(&ir.Data{
		Name:  name,
		Align: 8,
		Items: []ir.DataItem{ir.DataValues{Type: ir.Long, Values: values}},
	})

	return global
}

// thunk emits a function calling method with the receiver given as a data
// pointer, whether the method takes self by value or by pointer.
func (c *Codegen) thunk(table string, slot int, method *ast.FunctionDeclaration) string {
	name := fmt.Sprintf("%s.%d", table, slot)

	fn := &ir.Function{Name: name, Return: c.abi(method.Return)}
	b := ir.NewBuilder(fn)
	b.StartBlock("start")

	data := b.Temp("data")
	fn.Params = []ir.Param{{Type: ir.Long, Name: data}}

	// a struct value is passed as its address, like QBE aggregates
	args := []ir.Arg{{Type: c.abi(method.Params[0].Type), Value: data}}
	for _, param := range method.Params[1:] {
		temp := b.Temp(param.Name.Value)
		fn.Params = append(fn.Params, ir.Param{Type: c.abi(param.Type), Name: temp})
		args = append(args, ir.Arg{Type: c.abi(param.Type), Value: temp})
	}

	result, returns := b.Call(c.abi(method.Return), ir.Global{Name: method.Path.Dotify()}, args, ir.NotVariadic)
	if returns {
		b.Ret(result)
	} else {
		b.Ret(nil)
	}

	c.module.AddFunction(fn)
	return name
}

// dynamicCall calls an interface method through the value's vtable.
func (c *Codegen) dynamicCall(call *ast.MethodCall) operand {
	receiver := c.expr(call.Callee.(*ast.Field).Base, nil)
	data := c.fatPointer(receiver.value)
	table := c.fatLength(receiver.value)

	c.check(c.b.Compare(ir.Long, ir.Ne, table, ir.Int(0)), "blom.empty_interface", nil)

	method := c.b.Load(ir.Long, c.offset(table, uint64(call.Dynamic.Slot*8)))

	mark := len(c.temporaries)
	args := []ir.Arg{{Type: ir.Long, Value: data}}
	for i, arg := range call.Args {
		t := call.Dynamic.Params[i]
		value := c.convert(c.expr(arg, t), t)
		args = append(args, ir.Arg{Type: c.abi(t), Value: value.value})
	}

	result, ok := c.b.Call(c.abi(call.Dynamic.Return), method, args, ir.NotVariadic)
	c.freeTemporaries(mark)

	if !ok {
		return void
	}
	return operand{value: result, typ: call.Dynamic.Return}
}
