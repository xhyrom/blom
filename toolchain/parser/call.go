package parser

import (
	"blom/ast"
	"blom/debug"
	"blom/tokens"
)

func (p *Parser) parseCall(left ast.Node) ast.Call {
	switch left.Kind() {
	case ast.IdentifierNode, ast.PathNode:
		return p.parseFunctionCall(left)
	case ast.FieldNode:
		return p.parseMethodCall(left.(*ast.Field))
	}

	dbg := debug.NewSourceLocation(p.Source(), left.Location().Row, left.Location().Column)
	dbg.ThrowError("Expected identifier or path", true, debug.NewHint("Did you forget to add a function name?", "fn"))

	return nil
}

// Parses a function call that can have a form:
// <name>(<arguments>)
func (p *Parser) parseFunctionCall(left ast.Node) *ast.FunctionCall {
	p.Consume()

	var path *ast.Path
	if left.Kind() == ast.IdentifierNode {
		identifier := left.(*ast.IdentifierLiteral)
		path = &ast.Path{
			Segments: []ast.IdentifierLiteral{*identifier},
			Loc:      identifier.Loc,
		}
	} else {
		path = left.(*ast.Path)
	}

	args, argNames := p.parseCallArguments()

	last := p.Consume()

	if last.Kind != tokens.RightParenthesis {
		dbg := debug.NewSourceLocation(p.Source(), left.Location().Row, left.Location().Column)
		dbg.ThrowError("Expected closing parenthesis", true, debug.NewHint("Did you forget to add a closing parenthesis?", ")"))
	}

	return &ast.FunctionCall{
		Path:     *path,
		Args:     args,
		ArgNames: argNames,
		Loc:      last.Location,
	}
}

// Parses a method call that can have a form:
// <receiver>.<name>(<arguments>)
func (p *Parser) parseMethodCall(left *ast.Field) *ast.MethodCall {
	p.Consume()

	args, argNames := p.parseCallArguments()

	last := p.Consume()

	if last.Kind != tokens.RightParenthesis {
		dbg := debug.NewSourceLocation(p.Source(), left.Location().Row, left.Location().Column)
		dbg.ThrowError("Expected closing parenthesis", true, debug.NewHint("Did you forget to add a closing parenthesis?", ")"))
	}

	return &ast.MethodCall{
		Callee:   left,
		Args:     args,
		ArgNames: argNames,
		Loc:      last.Location,
	}
}

// Parses an infix call that can have a form:
// <left> <name> <right>
//
// where <name> is a function marked @infix, possibly module qualified:
// `a max b`, `a math::max b`. Infix calls bind looser than arithmetic and
// shifts and tighter than comparisons, and associate to the left.
func (p *Parser) parseInfixCall(left ast.Node) *ast.InfixCall {
	name := p.parseLiteral().(*ast.IdentifierLiteral)

	path := &ast.Path{Segments: []ast.IdentifierLiteral{*name}, Loc: name.Loc}
	if p.Current().Kind == tokens.DoubleColon {
		path = p.parsePath(name)
	}

	right := p.parseExpressionWithPrecedence(tokens.InfixPrecedence)
	if right == nil {
		dbg := debug.NewSourceLocationFromNode(p.Source(), path)
		dbg.ThrowError("Expected the right operand of the infix call", true)
	}

	return &ast.InfixCall{
		FunctionCall: &ast.FunctionCall{
			Path: *path,
			Args: []ast.Node{left, right},
			Loc:  name.Loc,
		},
		Loc: name.Loc,
	}
}

// parseCallArguments parses positional and `name: value` arguments while
// preserving their source order. A parallel name slice keeps existing AST
// consumers positional until semantic analysis.
func (p *Parser) parseCallArguments() ([]ast.Node, []*ast.IdentifierLiteral) {
	args := make([]ast.Node, 0)
	var names []*ast.IdentifierLiteral
	seenNames := make(map[string]bool)
	named := false

	// parentheses lift the condition restriction on struct literals
	previous := p.noStructLiteral
	p.noStructLiteral = false
	defer func() { p.noStructLiteral = previous }()

	for p.Current().Kind != tokens.RightParenthesis {
		var name *ast.IdentifierLiteral
		if p.Current().Kind == tokens.Identifier && p.Peek(1).Kind == tokens.Colon {
			token := p.Consume()
			p.Consume() // colon
			name = &ast.IdentifierLiteral{Value: token.Value, Loc: token.Location}
			if seenNames[token.Value] {
				dbg := debug.NewSourceLocationFromToken(p.Source(), token)
				dbg.ThrowError("Named argument '"+token.Value+"' is passed more than once", true)
			}
			seenNames[token.Value] = true
			named = true
		} else if named {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Current())
			dbg.ThrowError("Positional arguments cannot follow named arguments", true)
		}

		arg := p.parseExpression()
		if arg == nil {
			break
		}

		args = append(args, arg)
		names = append(names, name)

		if p.Current().Kind == tokens.Comma {
			p.Consume()
		}
	}

	return args, names
}
