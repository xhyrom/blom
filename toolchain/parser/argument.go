package parser

import (
	"blom/ast"
	"blom/debug"
	"blom/tokens"
	"unicode"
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

		p.validateDefaultReferences(&param, params)
	}

	if variadic && seenDefault {
		dbg := debug.NewSourceLocationFromNode(p.Source(), &params[len(params)-1].Name)
		dbg.ThrowError("Variadic functions cannot have default parameters", true)
	}
}

// validateDefaultReferences rejects captures of declaration parameters while
// allowing an inner block or match arm to shadow them with its own binding.
func (p *Parser) validateDefaultReferences(param *ast.Argument, params []ast.Argument) {
	forbidden := map[string]bool{"self": true}
	for _, other := range params {
		forbidden[other.Name.Value] = true
	}

	p.checkDefaultReferences(param.Default, param.Name.Value, forbidden, map[string]int{})
}

func copyBindings(bindings map[string]int) map[string]int {
	copy := make(map[string]int, len(bindings))
	for name, count := range bindings {
		copy[name] = count
	}
	return copy
}

func (p *Parser) checkDefaultReferences(node ast.Node, param string, forbidden map[string]bool, bindings map[string]int) {
	if node == nil {
		return
	}

	switch node := node.(type) {
	case *ast.IdentifierLiteral:
		if forbidden[node.Value] && bindings[node.Value] == 0 {
			dbg := debug.NewSourceLocationFromNode(p.Source(), node)
			dbg.ThrowError("Default value of '"+param+"' cannot reference parameter '"+node.Value+"'", true)
		}
		return
	case *ast.Block:
		inner := copyBindings(bindings)
		for _, statement := range node.Body {
			if declaration, ok := statement.(*ast.VariableDeclaration); ok {
				p.checkDefaultReferences(declaration.Init, param, forbidden, inner)
				inner[declaration.Name.Value]++
				continue
			}
			p.checkDefaultReferences(statement, param, forbidden, inner)
		}
		p.checkDefaultReferences(node.Value, param, forbidden, inner)
		return
	case *ast.VariableDeclaration:
		p.checkDefaultReferences(node.Init, param, forbidden, bindings)
		bindings[node.Name.Value]++
		return
	case *ast.Match:
		p.checkDefaultReferences(node.Value, param, forbidden, bindings)
		for _, arm := range node.Arms {
			inner := copyBindings(bindings)
			for _, pattern := range arm.Patterns {
				bindPattern(pattern, inner)
			}
			p.checkDefaultReferences(arm.Guard, param, forbidden, inner)
			p.checkDefaultReferences(arm.Body, param, forbidden, inner)
		}
		return
	case *ast.ForIn:
		p.checkDefaultReferences(node.Iterable, param, forbidden, bindings)
		inner := copyBindings(bindings)
		if node.Index != nil {
			inner[node.Index.Value]++
		}
		inner[node.Value.Value]++
		p.checkDefaultReferences(node.Block, param, forbidden, inner)
		return
	}

	root := true
	ast.Inspect(node, func(child ast.Node) bool {
		if root {
			root = false
			return true
		}
		p.checkDefaultReferences(child, param, forbidden, bindings)
		return false
	})
}

func bindPattern(pattern *ast.Pattern, bindings map[string]int) {
	if pattern.Kind == ast.NamePattern {
		name := pattern.Name()
		runes := []rune(name)
		if len(runes) > 0 && unicode.IsLower(runes[0]) {
			bindings[name]++
		}
	}
	for _, field := range pattern.Fields {
		bindPattern(field, bindings)
	}
}
