package types

import (
	"blom/ast"
	"blom/debug"
	"fmt"
)

func (a *TypeAnalyzer) analyzeLoopControl(statement ast.Node) {
	keyword := "break"
	if _, ok := statement.(*ast.Continue); ok {
		keyword = "continue"
	}

	dbg := debug.NewSourceLocationFromNode(a.Source, statement)
	if a.deferDepth > 0 && a.loopDepth <= a.deferLoopDepth {
		dbg.ThrowError(fmt.Sprintf("'%s' cannot escape a deferred body", keyword), true)
		return
	}

	if a.loopDepth > 0 {
		return
	}

	dbg.ThrowError(fmt.Sprintf("'%s' can only be used inside a loop", keyword), true)
}

// analyzeCast checks an explicit conversion `value as T`. Any numeric type
// (including char and bool) converts to any other; pointers convert to other
// pointers and to and from 64-bit integers.
func (a *TypeAnalyzer) analyzeCast(cast *ast.Cast) ast.Type {
	from := a.analyzeExpression(cast.Value)
	to := cast.Type
	a.validateType(to, cast)

	if !canCast(from, to) {
		dbg := debug.NewSourceLocationFromNode(a.Source, cast)
		dbg.ThrowError(fmt.Sprintf("Cannot cast '%s' to '%s'", from, to), true)
	}

	return to
}

func canCast(from ast.Type, to ast.Type) bool {
	if from.Equal(to) {
		return true
	}

	scalar := func(t ast.Type) bool {
		return !isAddressType(t) && (t.IsNumeric() || t == ast.Char || t == ast.Boolean)
	}

	wideInteger := func(t ast.Type) bool {
		return t == ast.Int64 || t == ast.UnsignedInt64
	}

	byteView := func(t ast.Type) bool {
		slice, ok := t.(ast.SliceType)
		return t == ast.String || ok && (slice.Element == ast.UnsignedInt8 || slice.Element == ast.Char)
	}

	switch {
	case byteView(from) && byteView(to):
		// a string and its bytes share one representation
		return true
	case scalar(from) && scalar(to):
		return true
	case isAddressType(from) && isAddressType(to):
		return true
	case isAddressType(from) && wideInteger(to), wideInteger(from) && isAddressType(to):
		return true
	}

	return false
}

func isAddressType(t ast.Type) bool {
	return t.IsPointer() || t == ast.CString || t.IsFunction()
}
