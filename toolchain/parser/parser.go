package parser

import (
	"blom/ast"
	"blom/debug"
	"blom/lexer"
	"blom/tokens"
	"fmt"
	"strings"
	"unicode/utf8"
)

type Parser struct {
	tokens      []tokens.Token
	previous    tokens.Token
	source      string
	annotations []ast.Annotation

	// noStructLiteral is set while parsing the condition of an if/while/for,
	// where `name {` starts the body, not a struct literal.
	noStructLiteral bool
}

func New(file string) *Parser {
	return &Parser{
		tokens:      make([]tokens.Token, 0),
		previous:    tokens.Token{},
		source:      file,
		annotations: make([]ast.Annotation, 0),
	}
}

func (p *Parser) AST(file string, code string) *ast.Program {
	lexer := lexer.New(file, code)

	for {
		token := lexer.Next()

		if token.Kind == tokens.Illegal {
			dbg := debug.NewSourceLocationFromToken(p.Source(), *token)
			dbg.ThrowError(illegalTokenMessage(token.Value), true)
		}

		p.tokens = append(p.tokens, *token)

		if token.Kind == tokens.Eof {
			break
		}
	}

	prog := ast.NewProgram()
	for !p.IsEof() {
		stmt := p.parseStatement()
		prog.Body = append(prog.Body, stmt)
	}

	return prog
}

func (p *Parser) Source() string {
	return p.source
}

func (p *Parser) IsEof() bool {
	if len(p.tokens) == 0 {
		return true
	}

	return p.tokens[0].Kind == tokens.Eof
}

func (p *Parser) Current() tokens.Token {
	return p.tokens[0]
}

func (p *Parser) Previous() tokens.Token {
	return p.previous
}

func (p *Parser) Peek(i int) tokens.Token {
	return p.tokens[i]
}

func (p *Parser) Consume() tokens.Token {
	prev := p.tokens[0]
	p.Advance()

	p.previous = prev

	return prev
}

func (p *Parser) Advance() {
	p.previous = p.tokens[0]
	p.tokens = p.tokens[1:]
}

func (p *Parser) parseStatement() ast.Node {
	statement, _ := p.parseStatementWithTail(false)
	return statement
}

func (p *Parser) parseBlockStatement() (ast.Node, bool) {
	return p.parseStatementWithTail(true)
}

func (p *Parser) parseStatementWithTail(allowTail bool) (ast.Node, bool) {
	p.collectAnnotations()

	var statement ast.Node

	switch p.Current().Kind {
	case tokens.Fun:
		return p.parseFunction(), false
	case tokens.Struct:
		return p.parseStruct(), false
	case tokens.Interface:
		return p.parseInterface(), false
	case tokens.Enum:
		return p.parseEnum(), false
	case tokens.Match:
		return p.structuralBlockStatement(p.parseMatch(), allowTail)
	case tokens.Return:
		statement = p.parseReturn()
	case tokens.Defer:
		return p.parseDefer(), false
	case tokens.If:
		return p.structuralBlockStatement(p.parseCondition(), allowTail)
	case tokens.For:
		return p.parseForLoop(), false
	case tokens.While:
		return p.parseWhileLoop(), false
	case tokens.Val, tokens.Var:
		statement = p.parseVariableDeclaration()
	case tokens.Import:
		statement = p.parseImport()
	case tokens.Break:
		statement = &ast.Break{Loc: p.Consume().Location}
	case tokens.Continue:
		statement = &ast.Continue{Loc: p.Consume().Location}
	case tokens.LeftCurlyBracket:
		return p.structuralBlockStatement(p.parseBlock(), allowTail)
	}

	expression := statement == nil
	if expression {
		statement = p.parseExpression()
	}

	if allowTail && expression && statement != nil && p.Current().Kind == tokens.RightCurlyBracket {
		return statement, true
	}

	if statement != nil && (p.IsEof() || p.Current().Kind != tokens.Semicolon) {
		dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
		dbg.ThrowError("Expected semicolon", true, debug.NewHint("Did you forget to add a semicolon?", ";"))
	}

	if statement != nil {
		p.Consume()
	}

	return statement, false
}

func (p *Parser) structuralBlockStatement(statement ast.Node, allowTail bool) (ast.Node, bool) {
	return statement, allowTail && p.Current().Kind == tokens.RightCurlyBracket
}

func (p *Parser) parseExpression() ast.Node {
	return p.parseExpressionWithPrecedence(tokens.LowestPrecedence)
}

func (p *Parser) parseExpressionWithPrecedence(precedence tokens.Precedence) ast.Node {
	// prefix
	var left ast.Node

	switch p.Current().Kind {
	case tokens.Identifier:
		left = p.parseLiteral()
		if p.Current().Kind == tokens.DoubleColon || p.typeArgsAhead() {
			left = p.parsePath(left)
		}
		if p.atStructLiteral() {
			left = p.parseStructLiteral(left)
		}
	case tokens.IntLiteral, tokens.FloatLiteral, tokens.StringLiteral, tokens.CharLiteral, tokens.BooleanLiteral:
		left = p.parseLiteral()
	case tokens.SizeOf:
		left = p.parseSizeOf()
	case tokens.LeftSquareBracket:
		left = p.parseArrayLiteral()
	case tokens.Match:
		left = p.parseMatch()
	case tokens.LeftParenthesis:
		left = p.parseGroupedExpression()
	case tokens.If:
		left = p.parseCondition()
	case tokens.LeftCurlyBracket:
		left = p.parseBlock()
	case tokens.Plus, tokens.Minus, tokens.Ampersand, tokens.Tilde, tokens.Asterisk, tokens.Not:
		left = p.parseUnaryExpression()
	}

	for p.Current().Kind != tokens.Semicolon && precedence < p.Current().Kind.Precedence() {
		// infix
		switch p.Current().Kind {
		case tokens.Equals,
			tokens.NotEquals,
			tokens.Plus,
			tokens.Minus,
			tokens.Asterisk,
			tokens.Slash,
			tokens.PercentSign,
			tokens.VerticalLine,
			tokens.CircumflexAccent,
			tokens.Ampersand,
			tokens.LessThan,
			tokens.LessThanOrEqual,
			tokens.DoubleLessThan,
			tokens.GreaterThan,
			tokens.GreaterThanOrEqual,
			tokens.DoubleGreaterThan,
			tokens.And,
			tokens.Or:
			left = p.parseBinaryExpression(left)
		case tokens.As:
			left = p.parseCast(left)
		case tokens.Identifier:
			left = p.parseInfixCall(left)
		case tokens.Dot:
			left = p.parseField(left)
		case tokens.DoubleColon:
			left = p.parsePath(left)
		case tokens.Assign, tokens.PlusAssign, tokens.MinusAssign, tokens.AsteriskAssign,
			tokens.SlashAssign, tokens.PercentAssign, tokens.AmpersandAssign, tokens.VerticalLineAssign,
			tokens.CircumflexAssign, tokens.DoubleLessThanAssign, tokens.DoubleGreaterThanAssign:
			left = p.parseAssignment(left)
		case tokens.LeftParenthesis:
			left = p.parseCall(left)
		case tokens.LeftSquareBracket:
			left = p.parseIndex(left)
		default:
			return left
		}
	}

	return left
}

// parseConditionExpression parses the condition of an if/while/for, where
// struct literals are not allowed (`if ready {` opens the body).
func (p *Parser) parseConditionExpression() ast.Node {
	previous := p.noStructLiteral
	p.noStructLiteral = true
	defer func() { p.noStructLiteral = previous }()

	return p.parseExpression()
}

func (p *Parser) parseGroupedExpression() ast.Node {
	p.Consume() // consume "("

	// parentheses lift the condition restriction: `if (Vec2 {}).x > 0 {`
	previous := p.noStructLiteral
	p.noStructLiteral = false
	exp := p.parseExpression()
	p.noStructLiteral = previous

	if p.Current().Kind != tokens.RightParenthesis {
		dbg := debug.NewSourceLocationFromToken(p.Source(), p.Previous())
		dbg.ThrowError("Expected closing parenthesis", true, debug.NewHint("Did you forget to add a closing parenthesis?", ")"))
	}
	token := p.Consume()

	return &ast.GroupedExpression{
		Expression: exp,
		Loc:        token.Location,
	}
}

func (p *Parser) parseUnaryExpression() ast.Node {
	operator := p.Consume()
	// every prefix operator binds tighter than any binary one: `-a * b` is
	// `(-a) * b`, `&x + 1` is `(&x) + 1`
	operand := p.parseExpressionWithPrecedence(tokens.UnaryPrecedence)

	if operand == nil {
		dbg := debug.NewSourceLocationFromToken(p.Source(), operator)
		dbg.ThrowError("Expected an operand", true)
	}

	return &ast.UnaryExpression{
		Operator: operator.Kind,
		Operand:  operand,
		Loc:      operator.Location,
	}
}

// Parses a cast that can have a form:
// <expression> as <type>
func (p *Parser) parseCast(value ast.Node) ast.Node {
	keyword := p.Consume()
	ty, _ := p.parseType()

	return &ast.Cast{
		Value: value,
		Type:  ty,
		Loc:   keyword.Location,
	}
}

func (p *Parser) parseBinaryExpression(left ast.Node) ast.Node {
	operator := p.Consume()
	right := p.parseExpressionWithPrecedence(operator.Kind.Precedence())

	if right == nil {
		dbg := debug.NewSourceLocationFromToken(p.Source(), operator)
		dbg.ThrowError("Expected right operand", true, debug.NewHint("Did you forget to add a right operand?", " a"))
	}

	return &ast.BinaryExpression{
		Left:     left,
		Operator: operator.Kind,
		Right:    right,
		Loc:      operator.Location,
	}
}

// illegalTokenMessage explains an Illegal token: the lexer stores either the
// offending character, an unknown escape like `\q`, or a description.
func illegalTokenMessage(value string) string {
	switch {
	case utf8.RuneCountInString(value) == 1:
		return fmt.Sprintf("Unexpected character '%s'", value)
	case strings.HasPrefix(value, "\\"):
		return fmt.Sprintf("Unknown escape sequence '%s'", value)
	default:
		return strings.ToUpper(value[:1]) + value[1:]
	}
}
