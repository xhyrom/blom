package types

import (
	"blom/ast"
	"blom/debug"
)

func (a *TypeAnalyzer) analyzeDefer(node *ast.Defer) {
	if a.deferDepth > 0 {
		dbg := debug.NewSourceLocationFromNode(a.Source, node)
		dbg.ThrowError("nested defer statements are not allowed", true)
		return
	}

	a.deferDepth++
	previousLoopDepth := a.deferLoopDepth
	a.deferLoopDepth = a.loopDepth
	defer func() {
		a.deferDepth--
		a.deferLoopDepth = previousLoopDepth
	}()

	switch body := node.Body.(type) {
	case ast.Call:
		a.analyzeCall(body)
	case *ast.Block:
		a.analyzeBlock(body)
	}
}
