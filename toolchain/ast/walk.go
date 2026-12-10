package ast

// Inspect traverses the tree rooted at node in depth-first order, calling
// visit for every node. If visit returns false the node's children are
// skipped. Nil nodes are not visited.
func Inspect(node Node, visit func(Node) bool) {
	if isNil(node) || !visit(node) {
		return
	}

	for _, child := range children(node) {
		Inspect(child, visit)
	}
}

func isNil(node Node) bool {
	switch n := node.(type) {
	case nil:
		return true
	case *Block:
		return n == nil
	case *Defer:
		return n == nil
	case *FunctionCall:
		return n == nil
	case *MethodCall:
		return n == nil
	}

	return false
}

func children(node Node) []Node {
	switch n := node.(type) {
	case *Program:
		return n.Body
	case *FunctionDeclaration:
		result := []Node{}
		for _, param := range n.Params {
			if param.Default != nil {
				result = append(result, param.Default)
			}
		}
		if n.Block != nil {
			result = append(result, n.Block)
		}
		return result
	case *InterfaceDeclaration:
		result := []Node{}
		for _, method := range n.Methods {
			for _, param := range method.Params {
				if param.Default != nil {
					result = append(result, param.Default)
				}
			}
		}
		return result
	case *Block:
		result := append([]Node{}, n.Body...)
		if !isNil(n.Value) {
			result = append(result, n.Value)
		}
		return result
	case *Return:
		return []Node{n.Value}
	case *Defer:
		return []Node{n.Body}
	case *If:
		result := []Node{n.Condition, n.Then}
		if n.Else != nil {
			result = append(result, n.Else)
		}
		return result
	case *WhileLoop:
		return []Node{n.Condition, n.Block, n.Step}
	case *VariableDeclaration:
		return []Node{n.Init}
	case *Assignment:
		return []Node{n.Left, n.Right}
	case *BinaryExpression:
		if n.Resolved != nil {
			return []Node{n.Resolved}
		}
		return []Node{n.Left, n.Right}
	case *UnaryExpression:
		return []Node{n.Operand}
	case *GroupedExpression:
		return []Node{n.Expression}
	case *Cast:
		return []Node{n.Value}
	case *Index:
		return []Node{n.Base, n.Index}
	case *Slice:
		return []Node{n.Base, n.Low, n.High}
	case *Range:
		return []Node{n.Low, n.High}
	case *ForIn:
		if n.Lowered != nil {
			return []Node{n.Lowered}
		}
		return []Node{n.Iterable, n.Block}
	case *InterpolatedString:
		return n.Parts
	case *ArrayLiteral:
		return n.Elements
	case *Match:
		result := []Node{n.Value}
		for _, arm := range n.Arms {
			for _, pattern := range arm.Patterns {
				result = append(result, patternLiterals(pattern)...)
			}
			if arm.Guard != nil {
				result = append(result, arm.Guard)
			}
			result = append(result, arm.Body)
		}
		return result
	case *FormatArgument:
		return []Node{n.Value}
	case *Field:
		return []Node{n.Base}
	case *FunctionCall:
		return n.Args
	case *MethodCall:
		if n.Resolved != nil {
			return []Node{n.Resolved}
		}
		if n.Dynamic != nil || n.Builtin != "" {
			return append([]Node{n.Callee.(*Field).Base}, n.Args...)
		}
		return append([]Node{n.Callee}, n.Args...)
	case *StructLiteral:
		result := make([]Node, len(n.Fields))
		for i, field := range n.Fields {
			result[i] = field.Value
		}
		return result
	case *InfixCall:
		var result []Node
		if n.FunctionCall != nil {
			result = append(result, n.FunctionCall)
		}
		if n.MethodCall != nil {
			result = append(result, n.MethodCall)
		}
		return result
	}

	return nil
}

func patternLiterals(pattern *Pattern) []Node {
	var result []Node
	if pattern.Literal != nil {
		result = append(result, pattern.Literal)
	}
	for _, field := range pattern.Fields {
		result = append(result, patternLiterals(field)...)
	}
	return result
}
