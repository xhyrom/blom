package types

import "blom/ast"

// normallyCompletes reports whether control can reach the end of node. It is
// intentionally independent of function returns: break and continue also
// prevent the current block from producing a value.
func normallyCompletes(node ast.Node) bool {
	switch node := node.(type) {
	case *ast.Return, *ast.Break, *ast.Continue:
		return false
	case *ast.Block:
		if node == nil {
			return false
		}
		for _, statement := range node.Body {
			if !normallyCompletes(statement) {
				return false
			}
		}
		return node.Value == nil || normallyCompletes(node.Value)
	case *ast.If:
		return node.Else == nil || normallyCompletes(node.Then) || normallyCompletes(node.Else)
	case *ast.Match:
		for _, arm := range node.Arms {
			if normallyCompletes(arm.Body) {
				return true
			}
		}
		return false
	case *ast.GroupedExpression:
		return normallyCompletes(node.Expression)
	}

	return true
}

// joinBranchTypes applies the same two-way assignability rules to a pair of
// value-producing control-flow branches that match uses for its arms.
func (a *TypeAnalyzer) joinBranchTypes(resultNode ast.Node, resultType ast.Type, nextNode ast.Node, nextType ast.Type) (ast.Type, bool) {
	if a.isOpenEnum(resultType) && a.adoptVariant(resultNode, resultType, nextType) {
		return nextType, true
	}
	if a.isAssignable(nextNode, nextType, resultType) {
		return resultType, true
	}
	if a.isAssignable(resultNode, resultType, nextType) {
		return nextType, true
	}
	return nil, false
}
