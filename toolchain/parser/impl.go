package parser

import (
	"blom/ast"
	"blom/debug"
	"blom/tokens"
	"strings"
)

type implBlock struct {
	target      ast.Type
	name        []string // the target's path segments
	params      []string // impl<T, U>
	annotations []ast.Annotation
}

// Parses an impl block that can have a form:
// impl ?(<annotations>) ?<T, ...> <type> { <methods> }
//
// Example:
//
//	impl @public<T> List<T> {
//	    fun new() -> Self { ... }
//	    fun len(&self) -> i64 { ... }
//	    fun push(&mut self, value: T) { ... }
//	}
//
// Methods become ordinary declarations of `Type::method`; `Self` stands for
// the type. Annotations of the block apply to every method.
func (p *Parser) parseImpl() []ast.Node {
	keyword := p.Consume()
	p.collectAnnotations()
	annotations := p.extractAnnotations()

	var params []string
	if p.Current().Kind == tokens.LessThan {
		params = p.parseTypeParams()
	}

	targetToken := p.Current()
	target, _ := p.parseType()

	block := &implBlock{target: target, params: params, annotations: annotations}

	switch t := target.(type) {
	case ast.StructType:
		block.name = strings.Split(t.Name, ".")
		// the arguments must be exactly the impl's parameters: impl<T> List<T>
		args := t.Args.List()
		valid := len(args) == len(params)
		for i, arg := range args {
			named, ok := arg.(ast.StructType)
			valid = valid && ok && named.Args == nil && named.Name == params[i]
		}
		if !valid {
			dbg := debug.NewSourceLocationFromToken(p.Source(), targetToken)
			dbg.ThrowError(
				"An impl block's type must list exactly its type parameters",
				true,
				debug.NewHint("Write impl<T> Name<T> { ... }", ""),
			)
		}
	case ast.TypeId:
		if len(params) > 0 {
			dbg := debug.NewSourceLocationFromToken(p.Source(), targetToken)
			dbg.ThrowError("A primitive type has no type parameters", true)
		}
		block.name = []string{t.String()}
	default:
		dbg := debug.NewSourceLocationFromToken(p.Source(), targetToken)
		dbg.ThrowError("Methods can only be added to structs and primitive types", true)
	}

	if p.Current().Kind != tokens.LeftCurlyBracket {
		dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
		dbg.ThrowError("Expected opening bracket", true, debug.NewHint("Did you forget to add an opening bracket?", " {"))
	}
	p.Consume()

	previous := p.impl
	p.impl = block
	defer func() { p.impl = previous }()

	var methods []ast.Node
	for p.Current().Kind != tokens.RightCurlyBracket {
		if p.IsEof() {
			dbg := debug.NewSourceLocationFromToken(p.Source(), keyword)
			dbg.ThrowError("Expected closing bracket of the impl block", true, debug.NewHint("Close the block", "}"))
		}

		if p.Current().Kind != tokens.Fun {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Current())
			dbg.ThrowError("An impl block contains only functions", true)
		}

		method := p.parseFunction()
		method.Annotations = append(append([]ast.Annotation{}, annotations...), method.Annotations...)
		methods = append(methods, p.substituteSelf(method, block))
	}
	p.Consume()

	return methods
}

// parseMethodName parses a method's name with its own type parameters and
// prefixes it with the impl's type.
func (p *Parser) parseMethodName() (*ast.Path, []string, int) {
	if p.Current().Kind != tokens.Identifier {
		dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
		dbg.ThrowError("Expected identifier", true, debug.NewHint("Name the method", " <name>"))
	}

	name := p.Consume()

	var own []string
	if p.Current().Kind == tokens.LessThan {
		own = p.parseTypeParams()
	}

	segments := make([]ast.IdentifierLiteral, 0, len(p.impl.name)+1)
	for _, segment := range p.impl.name {
		segments = append(segments, ast.IdentifierLiteral{Value: segment, Loc: name.Location})
	}
	segments = append(segments, ast.IdentifierLiteral{Value: name.Value, Loc: name.Location})

	params := append(append([]string{}, p.impl.params...), own...)
	return &ast.Path{Segments: segments, Loc: name.Location}, params, len(p.impl.params)
}

// parseSelf parses a leading `self`, `&self` or `&mut self` parameter.
func (p *Parser) parseSelf() (ast.Argument, bool, bool) {
	start := p.Current()
	self := ast.StructType{Name: "Self"}

	switch {
	case start.Kind == tokens.Identifier && start.Value == "self" && p.Peek(1).Kind != tokens.Colon:
		p.Consume()
		return ast.Argument{Name: ast.IdentifierLiteral{Value: "self", Loc: start.Location}, Type: self, Loc: start.Location}, false, true
	case start.Kind == tokens.Ampersand:
		p.Consume()
		mutable := p.Current().Kind == tokens.Identifier && p.Current().Value == "mut"
		if mutable {
			p.Consume()
		}

		if p.Current().Kind != tokens.Identifier || p.Current().Value != "self" {
			dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
			dbg.ThrowError("Expected 'self'", true, debug.NewHint("Take the receiver by pointer", " self"))
		}
		p.Consume()

		return ast.Argument{Name: ast.IdentifierLiteral{Value: "self", Loc: start.Location}, Type: ast.NewPointer(self), Loc: start.Location}, !mutable, true
	}

	return ast.Argument{}, false, false
}

// substituteSelf replaces `Self` in a method by the impl's type: in types,
// struct literals and paths like `Self::new()`.
func (p *Parser) substituteSelf(method *ast.FunctionDeclaration, block *implBlock) *ast.FunctionDeclaration {
	method = ast.Instantiate(method, ast.Substitution{"Self": block.target})

	var targetArgs []ast.Type
	if s, ok := block.target.(ast.StructType); ok {
		targetArgs = s.Args.List()
	}

	if method.Block != nil {
		ast.Inspect(method.Block, func(node ast.Node) bool {
			call, ok := node.(*ast.FunctionCall)
			if !ok || len(call.Path.Segments) == 0 || call.Path.Segments[0].Value != "Self" {
				return true
			}

			segments := make([]ast.IdentifierLiteral, 0, len(block.name)+len(call.Path.Segments))
			for i, segment := range block.name {
				literal := ast.IdentifierLiteral{Value: segment, Loc: call.Path.Segments[0].Loc}
				if i == len(block.name)-1 {
					literal.TypeArgs = targetArgs
				}
				segments = append(segments, literal)
			}
			call.Path.Segments = append(segments, call.Path.Segments[1:]...)
			return true
		})
	}

	return method
}
