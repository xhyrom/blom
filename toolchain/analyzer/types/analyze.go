package types

import (
	"blom/analyzer/manager"
	"blom/ast"
	"blom/debug"
	"blom/scope"
	"fmt"
	"math"
)

type TypeAnalyzer struct {
	Source          string
	Program         *ast.Program
	Scopes          *scope.Scopes[*Variable]
	FunctionManager *manager.FunctionManager
	StructManager   *manager.StructManager
	Templates       *Templates
	Context         *AnalysisContext

	currentFunction *ast.FunctionDeclaration
	loopDepth       int
	deferDepth      int
	deferLoopDepth  int
	currentNode     ast.Node
	// interpolated strings used as call arguments, the only place they may
	// appear
	temporaries map[*ast.InterpolatedString]bool
	interfaces  map[string]*ast.InterfaceDeclaration
	// variant constructors whose type arguments the context decides
	openVariants map[*ast.VariantRef]openVariant
}

type Variable struct {
	Type    ast.Type
	Mutable bool
}

func New(file string, program *ast.Program, functionManager *manager.FunctionManager, structManager *manager.StructManager, templates *Templates) *TypeAnalyzer {
	return &TypeAnalyzer{
		Source:          file,
		Program:         program,
		Scopes:          scope.NewScopes[*Variable](),
		FunctionManager: functionManager,
		StructManager:   structManager,
		Templates:       templates,
		Context:         NewAnalysisContext(),
		temporaries:     make(map[*ast.InterpolatedString]bool),
		interfaces:      builtinInterfaces(),
		openVariants:    make(map[*ast.VariantRef]openVariant),
	}
}

func (a *TypeAnalyzer) Analyze() {
	a.registerInterfaces()

	// instances of generics are appended while analyzing; they are
	// analyzed in turn
	for i := 0; i < len(a.Program.Body); i++ {
		a.analyzeStatement(a.Program.Body[i])
	}
	a.checkOpenVariants()

	a.Program.Interfaces = make(map[string]bool, len(a.interfaces))
	for name := range a.interfaces {
		a.Program.Interfaces[name] = true
	}

	// templates themselves are not compiled
	body := a.Program.Body[:0]
	for _, node := range a.Program.Body {
		switch node := node.(type) {
		case *ast.FunctionDeclaration:
			if node.IsGeneric() {
				continue
			}
		case *ast.StructDeclaration:
			if node.IsGeneric() {
				continue
			}
		case *ast.InterfaceDeclaration:
			continue
		}
		body = append(body, node)
	}
	a.Program.Body = body
}

func (a *TypeAnalyzer) analyzeStatement(statement ast.Node) (ast.Type, bool) {
	switch statement := statement.(type) {
	case *ast.FunctionDeclaration:
		if !statement.IsGeneric() {
			defer a.enterInstance(statement)()
			a.analyzeFunctionDeclaration(statement)
		}
	case *ast.StructDeclaration:
		if !statement.IsGeneric() {
			defer a.enterInstance(statement)()
			a.analyzeStructDeclaration(statement)
		}
	case *ast.InterfaceDeclaration:
		// conformance is checked where structs implement it; defaults are
		// checked here when they need no generic substitution
		if len(statement.TypeParams) == 0 {
			for _, method := range statement.Methods {
				a.analyzeDefaultParameters(method.Params)
			}
		}
	case *ast.VariableDeclaration:
		a.analyzeVariableDeclarationStatement(statement)
	case *ast.WhileLoop:
		a.analyzeWhileLoopStatement(statement)
	case *ast.Defer:
		a.analyzeDefer(statement)
	case *ast.Return:
		a.analyzeReturn(statement)
	case *ast.Break, *ast.Continue:
		a.analyzeLoopControl(statement)
	case *ast.ForIn:
		a.analyzeForIn(statement)
	case *ast.FunctionCall, *ast.MethodCall, *ast.InfixCall:
		a.analyzeCall(statement.(ast.Call))
	case *ast.Match:
		a.analyzeMatch(statement)
	default:
		if statement.Kind() != ast.IfNode && statement.Kind() != ast.AssignmentNode && statement.Kind() != ast.BlockNode {
			dbg := debug.NewSourceLocationAt(a.Source, statement.Location())
			dbg.ThrowWarning(
				"This expression has no effect on the program's behavior.",
				true,
				debug.NewHint(
					"Consider removing this statement as it does not affect the program's behavior.",
					"",
				),
			)
		}

		return a.analyzeExpression(statement), true
	}

	return ast.Void, false
}

func (a *TypeAnalyzer) analyzeExpression(expression ast.Node) ast.Type {
	switch expression.(type) {
	case *ast.IntLiteral:
		literal := expression.(*ast.IntLiteral)
		magnitude := literal.Magnitude
		if magnitude == 0 && literal.Value != 0 {
			magnitude = uint64(literal.Value)
		}
		if magnitude > math.MaxInt64 {
			return ast.UnsignedInt64
		}
		// literals that don't fit an i32 are i64
		if literal.Value < math.MinInt32 || literal.Value > math.MaxInt32 {
			return ast.Int64
		}
		return ast.Int32
	case *ast.FloatLiteral:
		return ast.Float64
	case *ast.StringLiteral:
		return ast.String
	case *ast.CharLiteral:
		return ast.Char
	case *ast.IdentifierLiteral:
		identifier := expression.(*ast.IdentifierLiteral)
		return a.analyzeIdentifier(identifier)
	case *ast.BooleanLiteral:
		return ast.Boolean
	case *ast.BinaryExpression:
		binaryExpression := expression.(*ast.BinaryExpression)
		return a.analyzeBinaryExpression(binaryExpression)
	case *ast.UnaryExpression:
		unaryExpression := expression.(*ast.UnaryExpression)
		return a.analyzeUnaryExpression(unaryExpression)
	case *ast.If:
		ifExpression := expression.(*ast.If)
		return a.analyzeIf(ifExpression)
	case *ast.Assignment:
		assignmentExpression := expression.(*ast.Assignment)
		return a.analyzeAssignment(assignmentExpression)
	case *ast.FunctionCall, *ast.MethodCall, *ast.InfixCall:
		return a.analyzeCall(expression.(ast.Call))
	case *ast.Block:
		blockStatement := expression.(*ast.Block)
		return a.analyzeBlock(blockStatement)
	case *ast.GroupedExpression:
		return a.analyzeExpression(expression.(*ast.GroupedExpression).Expression)
	case *ast.Cast:
		return a.analyzeCast(expression.(*ast.Cast))
	case *ast.StructLiteral:
		return a.analyzeStructLiteral(expression.(*ast.StructLiteral))
	case *ast.Field:
		return a.analyzeField(expression.(*ast.Field))
	case *ast.InterpolatedString:
		return a.analyzeInterpolation(expression.(*ast.InterpolatedString))
	case *ast.Index:
		return a.analyzeIndex(expression.(*ast.Index))
	case *ast.ArrayLiteral:
		return a.analyzeArrayLiteral(expression.(*ast.ArrayLiteral))
	case *ast.Slice:
		return a.analyzeSlice(expression.(*ast.Slice))
	case *ast.Match:
		return a.analyzeMatch(expression.(*ast.Match))
	case *ast.Path:
		path := expression.(*ast.Path)
		if t, ok := a.analyzeVariantValue(path, *path, &path.Variant); ok {
			return t
		}
		dbg := debug.NewSourceLocationFromNode(a.Source, path)
		dbg.ThrowError(fmt.Sprintf("Unknown value '%s'", displayName(path.Plain())), true)
	case *ast.SizeOf:
		sizeOf := expression.(*ast.SizeOf)
		a.validateType(sizeOf.Type, sizeOf)
		return ast.UnsignedInt64
	}

	return ast.Void
}

func (a *TypeAnalyzer) canBeImplicitlyCast(from ast.Type, to ast.Type) bool {
	// strings are values of their own; C strings convert explicitly
	if from == ast.String || to == ast.String {
		return from == to
	}

	if from.IsFunction() && to.IsPointer() && to.(ast.PointerType).Dereference() == ast.Void {
		return true
	}

	if from.IsPointer() && from.(ast.PointerType).Dereference() == ast.Void && to.IsFunction() {
		return true
	}

	if from.IsFunction() && to.IsFunction() {
		var fromFunction ast.FunctionType
		var toFunction ast.FunctionType

		if from.IsPointer() {
			from = from.(ast.PointerType).Dereference()
			fromFunction = from.(ast.FunctionType)
		} else {
			fromFunction = from.(ast.FunctionType)
		}

		if to.IsPointer() {
			to = to.(ast.PointerType).Dereference()
			toFunction = to.(ast.FunctionType)
		} else {
			toFunction = to.(ast.FunctionType)
		}

		if fromFunction.ReturnType != toFunction.ReturnType {
			return false
		}

		if len(fromFunction.Arguments) != len(toFunction.Arguments) {
			return false
		}

		for i, fromArg := range fromFunction.Arguments {
			toArg := toFunction.Arguments[i]

			if fromArg != toArg {
				return false
			}
		}

		return true
	}

	if (from.IsFunction() && !to.IsFunction()) || (!from.IsFunction() && to.IsFunction()) {
		return false
	}

	if from.IsPointer() && from.(ast.PointerType).Dereference() == ast.Void {
		return true
	}

	if to.IsPointer() && to.(ast.PointerType).Dereference() == ast.Void {
		return true
	}

	if from == to {
		return true
	}

	if from.IsNumeric() || from == ast.Char {
		return ast.CanWidenNumeric(from, to)
	}

	return false
}

func (a *TypeAnalyzer) GetContext() *AnalysisContext {
	return a.Context
}
