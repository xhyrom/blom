package resolver

import (
	"blom/ast"
)

// walk calls visit for every function call reachable from node.
func walk(node ast.Node, visit func(*ast.FunctionCall)) {
	switch n := node.(type) {
	case nil:
		return
	case *ast.Block:
		if n == nil {
			return
		}
		for _, statement := range n.Body {
			walk(statement, visit)
		}
	case *ast.Return:
		walk(n.Value, visit)
	case *ast.If:
		walk(n.Condition, visit)
		if n.Then != nil {
			walk(n.Then, visit)
		}
		if n.Else != nil {
			walk(n.Else, visit)
		}
	case *ast.WhileLoop:
		walk(n.Condition, visit)
		if n.Block != nil {
			walk(n.Block, visit)
		}
	case *ast.VariableDeclaration:
		walk(n.Init, visit)
	case *ast.Assignment:
		walk(n.Left, visit)
		walk(n.Right, visit)
	case *ast.BinaryExpression:
		walk(n.Left, visit)
		walk(n.Right, visit)
	case *ast.UnaryExpression:
		walk(n.Operand, visit)
	case *ast.GroupedExpression:
		walk(n.Expression, visit)
	case *ast.Field:
		walk(n.Base, visit)
	case *ast.FunctionCall:
		for _, arg := range n.Args {
			walk(arg, visit)
		}
		visit(n)
	case *ast.MethodCall:
		walk(n.Callee, visit)
		for _, arg := range n.Args {
			walk(arg, visit)
		}
	case *ast.InfixCall:
		if n.FunctionCall != nil {
			walk(n.FunctionCall, visit)
		}
		if n.MethodCall != nil {
			walk(n.MethodCall, visit)
		}
	}
}
