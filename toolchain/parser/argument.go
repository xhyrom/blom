package parser

import (
	"blom/ast"
	"blom/debug"
	"blom/tokens"
)

// Parses a argument that can have a form:
// <argument> : <type>
//
// where:
// - <argument> is the name of the argument
// - <type> is the type of the argument
func (p *Parser) parseArgument() *ast.Argument {
	if p.Current().Kind != tokens.Identifier {
		dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
		dbg.ThrowError("Expected identifier", true, debug.NewHint("Did you forget to add an argument name?", "<name>"))
	}

	argument := p.parseLiteral().(*ast.IdentifierLiteral)

	if p.Current().Kind != tokens.Colon {
		dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
		dbg.ThrowError("Expected colon and type", true, debug.NewHint("Did you forget to add a colon and type?", ": i32"))
	}
	p.Consume()

	ty, loc := p.parseType()

	var defaultValue ast.Node
	if p.Current().Kind == tokens.Assign {
		p.Consume()
		defaultValue = p.parseExpression()
	}

	return &ast.Argument{
		Name:    *argument,
		Type:    ty,
		Default: defaultValue,
		Loc:     loc,
	}
}

// validateParameters enforces the simple default-argument contract shared
// by functions and interface methods.
func (p *Parser) validateParameters(params []ast.Argument, variadic bool) {
	seenDefault := false
	for _, param := range params {
		if param.Default == nil {
			if seenDefault {
				dbg := debug.NewSourceLocationFromNode(p.Source(), &param.Name)
				dbg.ThrowError("Default parameters must come after all required parameters", true)
			}
			continue
		}

		seenDefault = true
		if param.Name.Value == "self" {
			dbg := debug.NewSourceLocationFromNode(p.Source(), &param.Name)
			dbg.ThrowError("The receiver 'self' cannot have a default value", true)
		}

		ast.Inspect(param.Default, func(node ast.Node) bool {
			identifier, ok := node.(*ast.IdentifierLiteral)
			if ok && identifier.Value == "self" {
				dbg := debug.NewSourceLocationFromNode(p.Source(), identifier)
				dbg.ThrowError("Default value of '"+param.Name.Value+"' cannot reference parameter 'self'", true)
			}
			return true
		})

		for _, other := range params {
			name := other.Name.Value
			ast.Inspect(param.Default, func(node ast.Node) bool {
				identifier, ok := node.(*ast.IdentifierLiteral)
				if ok && identifier.Value == name {
					dbg := debug.NewSourceLocationFromNode(p.Source(), identifier)
					dbg.ThrowError("Default value of '"+param.Name.Value+"' cannot reference parameter '"+name+"'", true)
				}
				return true
			})
		}
	}

	if variadic && seenDefault {
		dbg := debug.NewSourceLocationFromNode(p.Source(), &params[len(params)-1].Name)
		dbg.ThrowError("Variadic functions cannot have default parameters", true)
	}
}
