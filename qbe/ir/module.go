package ir

import (
	"fmt"
	"strings"
)

// Module is a compilation unit: aggregate types, data and functions.
type Module struct {
	Types     []*Aggregate
	Data      []*Data
	Functions []*Function
}

// AddType appends an aggregate type definition and returns it.
func (m *Module) AddType(t *Aggregate) *Aggregate {
	m.Types = append(m.Types, t)
	return t
}

// AddData appends a data definition and returns it.
func (m *Module) AddData(d *Data) *Data {
	m.Data = append(m.Data, d)
	return d
}

// AddFunction appends a function definition and returns it.
func (m *Module) AddFunction(f *Function) *Function {
	m.Functions = append(m.Functions, f)
	return f
}

// Function returns the function called name, or nil.
func (m *Module) Function(name string) *Function {
	for _, f := range m.Functions {
		if f.Name == name {
			return f
		}
	}
	return nil
}

// Type returns the aggregate type called name, or nil.
func (m *Module) Type(name string) *Aggregate {
	for _, t := range m.Types {
		if t.Name == name {
			return t
		}
	}
	return nil
}

// orderedTypes returns the aggregates to define: m.Types in order, then
// aggregates only referenced from fields or function signatures and calls,
// each one preceded by the aggregates it depends on (the IL requires types
// to be defined before use).
func (m *Module) orderedTypes() []*Aggregate {
	var out []*Aggregate
	done := map[*Aggregate]bool{}
	names := map[string]*Aggregate{}
	var visit func(a *Aggregate, path []*Aggregate)
	visit = func(a *Aggregate, path []*Aggregate) {
		if done[a] {
			return
		}
		for _, p := range path {
			if p == a {
				panic(fmt.Sprintf("ir: type :%s contains itself", a.Name))
			}
		}
		if other, ok := names[a.Name]; ok && other != a {
			panic(fmt.Sprintf("ir: two different types are named :%s", a.Name))
		}
		names[a.Name] = a
		for _, d := range a.deps() {
			visit(d, append(path, a))
		}
		done[a] = true
		out = append(out, a)
	}
	use := func(t Type) {
		if a, ok := t.(*Aggregate); ok {
			visit(a, nil)
		}
	}
	for _, t := range m.Types {
		visit(t, nil)
	}
	for _, f := range m.Functions {
		use(f.Return)
		for _, p := range f.Params {
			use(p.Type)
		}
		for _, b := range f.Blocks {
			for _, s := range b.Stmts {
				if c, ok := s.Instr.(Call); ok {
					use(s.Type)
					for _, a := range c.Args {
						use(a.Type)
					}
				}
			}
		}
	}
	return out
}

// String renders the module: type definitions, then data definitions, then
// functions, each group separated by a blank line, with a blank line between
// functions and a trailing newline. The output only depends on the module's
// contents.
func (m *Module) String() string {
	var sections []string
	if types := m.orderedTypes(); len(types) > 0 {
		defs := make([]string, len(types))
		for i, t := range types {
			defs[i] = t.Definition()
		}
		sections = append(sections, strings.Join(defs, "\n"))
	}
	if len(m.Data) > 0 {
		defs := make([]string, len(m.Data))
		for i, d := range m.Data {
			defs[i] = d.String()
		}
		sections = append(sections, strings.Join(defs, "\n"))
	}
	for _, f := range m.Functions {
		sections = append(sections, f.String())
	}
	if len(sections) == 0 {
		return ""
	}
	return strings.Join(sections, "\n\n") + "\n"
}
