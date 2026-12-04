package resolver

import (
	"blom/ast"
)

// walk calls visit for every function call reachable from node.
func walk(node ast.Node, visit func(*ast.FunctionCall)) {
	ast.Inspect(node, func(n ast.Node) bool {
		if call, ok := n.(*ast.FunctionCall); ok {
			visit(call)
		}

		return true
	})
}
