package parser

import (
	"blom/ast"
	"blom/debug"
	"blom/tokens"
)

func (p *Parser) parseVariableDeclaration() *ast.VariableDeclaration {
	// `var` declares a mutable binding, `val` an immutable one.
	mutable := p.Consume().Kind == tokens.Var

	if p.Current().Kind != tokens.Identifier {
		dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
		dbg.ThrowError("Expected variable name", true, debug.NewHint("Name the variable", " name"))
	}

	identifier := p.Consume()
	name := ast.IdentifierLiteral{Value: identifier.Value, Loc: identifier.Location}

	// the type is optional when there is an initial value: `var x = 5;`
	var ty ast.Type
	if p.Current().Kind == tokens.Colon {
		p.Consume()
		ty, _ = p.parseType()
	}

	if p.Current().Kind != tokens.Assign {
		if ty == nil {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
			dbg.ThrowError(
				"A variable needs a type or an initial value",
				true,
				debug.NewHint("Give it a type", ": i32"),
				debug.NewHint("Or give it a value", " = 0"),
			)
		}

		return &ast.VariableDeclaration{
			Name:    name,
			Type:    ty,
			Mutable: mutable,
			Loc:     identifier.Location,
		}
	}

	p.Consume()
	value := p.parseExpression()

	if value == nil {
		dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
		dbg.ThrowError("Expected value for variable declaration", true, debug.NewHint("Did you forget to add a value?", ""))
	}

	return &ast.VariableDeclaration{
		Name:    name,
		Type:    ty,
		Init:    value,
		Mutable: mutable,
		Loc:     identifier.Location,
	}
}

func (p *Parser) parseAssignment(left ast.Node) ast.Node {
	operator := p.Consume()

	right := p.parseExpression()

	if right == nil {
		dbg := debug.NewSourceLocationFromToken(p.Source(), operator)
		dbg.ThrowError("Expected right operand", true, debug.NewHint("Did you forget to add a right operand?", ""))
	}

	assignment := &ast.Assignment{
		Left:  left,
		Right: right,
		Loc:   operator.Location,
	}

	if op, compound := operator.Kind.CompoundOperator(); compound {
		assignment.Operator = op
	}

	return assignment
}
