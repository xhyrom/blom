package parser

import (
	"blom/ast"
	"blom/debug"
	"blom/tokens"
)

// Parses an interface declaration that can have a form:
// interface ?(<annotations>) <name> ?<T, ...> { fun <name>(<params>) -> <type>; ... }
//
// Example:
//
//	interface @public Shape {
//	    fun area() -> f64;
//	    fun scale(factor: f64);
//	}
func (p *Parser) parseInterface() *ast.InterfaceDeclaration {
	keyword := p.Consume()
	p.collectAnnotations()

	if p.Current().Kind != tokens.Identifier {
		dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
		dbg.ThrowError("Expected interface name", true, debug.NewHint("Name the interface", " Name"))
	}
	name := p.Consume()

	declaration := &ast.InterfaceDeclaration{
		Path: ast.Path{
			Segments: []ast.IdentifierLiteral{{Value: name.Value, Loc: name.Location}},
			Loc:      name.Location,
		},
		Annotations: p.extractAnnotations(),
		Loc:         keyword.Location,
	}

	if p.Current().Kind == tokens.LessThan {
		params, bounds := p.parseTypeParams()
		if hasBounds(bounds) {
			dbg := debug.NewSourceLocationFromToken(p.Source(), name)
			dbg.ThrowError("The type parameters of an interface can't have bounds", true)
		}
		declaration.TypeParams = params
	}

	if p.Current().Kind != tokens.LeftCurlyBracket {
		dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
		dbg.ThrowError("Expected opening bracket", true, debug.NewHint("Did you forget to add an opening bracket?", " {"))
	}
	p.Consume()

	for p.Current().Kind != tokens.RightCurlyBracket {
		if p.IsEof() || p.Current().Kind != tokens.Fun {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
			dbg.ThrowError("An interface contains only method signatures", true, debug.NewHint("Declare a method", " fun name() -> T;"))
		}
		p.Consume()

		if p.Current().Kind != tokens.Identifier {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
			dbg.ThrowError("Expected method name", true)
		}
		methodName := p.Consume()
		method := ast.InterfaceMethod{Name: ast.IdentifierLiteral{Value: methodName.Value, Loc: methodName.Location}, Return: ast.Void}

		if p.Current().Kind != tokens.LeftParenthesis {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
			dbg.ThrowError("Expected opening parenthesis", true, debug.NewHint("The receiver is implicit; list the other parameters", "("))
		}
		p.Consume()

		for p.Current().Kind != tokens.RightParenthesis {
			method.Params = append(method.Params, *p.parseArgument())
			if p.Current().Kind == tokens.Comma {
				p.Consume()
			} else if p.Current().Kind != tokens.RightParenthesis {
				dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
				dbg.ThrowError("Expected parameter or closing parenthesis", true)
			}
		}
		p.Consume()
		p.validateParameters(method.Params, false)

		if p.Current().Kind == tokens.Minus && p.Peek(1).Kind == tokens.GreaterThan {
			p.Consume()
			p.Consume()
			method.Return, _ = p.parseType()
		}

		if p.Current().Kind != tokens.Semicolon {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
			dbg.ThrowError("Expected semicolon", true, debug.NewHint("Interface methods have no body", ";"))
		}
		p.Consume()

		declaration.Methods = append(declaration.Methods, method)
	}
	p.Consume()

	return declaration
}
