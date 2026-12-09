package tests

import (
	"blom/ast"
	"blom/parser"
	"reflect"
	"testing"
)

func parseBlockProgram(source string) *ast.Program {
	return parser.New("test.blom").AST("test.blom", source)
}

func TestBlockTailExpression(t *testing.T) {
	program := parseBlockProgram("{ work(); 42 }")
	block := program.Body[0].(*ast.Block)

	if len(block.Body) != 1 {
		t.Fatalf("Body length = %d, want 1", len(block.Body))
	}
	if _, ok := block.Body[0].(*ast.FunctionCall); !ok {
		t.Errorf("Body[0] has kind %v, want function call", block.Body[0].Kind())
	}

	value, ok := block.Value.(*ast.IntLiteral)
	if !ok {
		t.Fatalf("Value = %T, want *ast.IntLiteral", block.Value)
	}
	if value.Value != 42 {
		t.Errorf("tail value = %d, want 42", value.Value)
	}
}

func TestBlockExpressionStatementHasNoTail(t *testing.T) {
	program := parseBlockProgram("{ 42; }")
	block := program.Body[0].(*ast.Block)

	if len(block.Body) != 1 {
		t.Fatalf("Body length = %d, want 1", len(block.Body))
	}
	if value, ok := block.Body[0].(*ast.IntLiteral); !ok || value.Value != 42 {
		t.Errorf("Body[0] = %#v, want integer literal 42", block.Body[0])
	}
	if value := block.Value; value != nil {
		t.Errorf("Value = %T, want nil for a semicolon-terminated expression", value)
	}
}

func TestEmptyBlockHasNoTail(t *testing.T) {
	program := parseBlockProgram("{}")
	block := program.Body[0].(*ast.Block)

	if len(block.Body) != 0 {
		t.Errorf("Body length = %d, want 0", len(block.Body))
	}
	if value := block.Value; value != nil {
		t.Errorf("Value = %T, want nil for an empty block", value)
	}
}

func TestElseIfUsesSyntheticElseBlockValue(t *testing.T) {
	program := parseBlockProgram("if a { work(); } else if b { other(); }")
	outer := program.Body[0].(*ast.If)

	if outer.Else == nil {
		t.Fatal("outer if has no else block")
	}
	if len(outer.Else.Body) != 0 {
		t.Errorf("synthetic else Body length = %d, want 0", len(outer.Else.Body))
	}
	nested, ok := outer.Else.Value.(*ast.If)
	if !ok {
		t.Fatalf("synthetic else Value = %T, want *ast.If", outer.Else.Value)
	}
	condition, ok := nested.Condition.(*ast.IdentifierLiteral)
	if !ok || condition.Value != "b" {
		t.Errorf("nested condition = %#v, want identifier b", nested.Condition)
	}
}

func TestElseIfInitializerUsesSyntheticElseBlockValue(t *testing.T) {
	program := parseBlockProgram("val x = if a { 1 } else if b { 2 } else { 3 };")
	declaration := program.Body[0].(*ast.VariableDeclaration)
	outer, ok := declaration.Init.(*ast.If)
	if !ok {
		t.Fatalf("initializer = %T, want *ast.If", declaration.Init)
	}

	assertIntTail(t, outer.Then, 1)
	nested, ok := outer.Else.Value.(*ast.If)
	if !ok {
		t.Fatalf("synthetic else Value = %T, want *ast.If", outer.Else.Value)
	}
	if len(outer.Else.Body) != 0 {
		t.Errorf("synthetic else Body length = %d, want 0", len(outer.Else.Body))
	}
	assertIntTail(t, nested.Then, 2)
	assertIntTail(t, nested.Else, 3)
}

func TestPlainIfInitializer(t *testing.T) {
	program := parseBlockProgram("val x = if a { 1 } else { 2 };")
	declaration := program.Body[0].(*ast.VariableDeclaration)
	branch, ok := declaration.Init.(*ast.If)
	if !ok {
		t.Fatalf("initializer = %T, want *ast.If", declaration.Init)
	}

	assertIntTail(t, branch.Then, 1)
	assertIntTail(t, branch.Else, 2)
}

func assertIntTail(t *testing.T, block *ast.Block, want int64) {
	t.Helper()
	value, ok := block.Value.(*ast.IntLiteral)
	if !ok {
		t.Fatalf("Value = %T, want *ast.IntLiteral", block.Value)
	}
	if value.Value != want {
		t.Errorf("tail value = %d, want %d", value.Value, want)
	}
}

func TestStandaloneBlockInitializer(t *testing.T) {
	program := parseBlockProgram("val x = { work(); 42 };")
	declaration := program.Body[0].(*ast.VariableDeclaration)
	block, ok := declaration.Init.(*ast.Block)
	if !ok {
		t.Fatalf("initializer = %T, want *ast.Block", declaration.Init)
	}

	if len(block.Body) != 1 {
		t.Errorf("Body length = %d, want 1", len(block.Body))
	}
	assertIntTail(t, block, 42)
}

func TestIfExpressionAsBlockTail(t *testing.T) {
	program := parseBlockProgram("val x = { if ready { 1 } else { 2 } };")
	declaration := program.Body[0].(*ast.VariableDeclaration)
	block := declaration.Init.(*ast.Block)

	if len(block.Body) != 0 {
		t.Errorf("Body length = %d, want 0", len(block.Body))
	}
	branch, ok := block.Value.(*ast.If)
	if !ok {
		t.Fatalf("Value = %T, want *ast.If", block.Value)
	}
	assertIntTail(t, branch.Then, 1)
	assertIntTail(t, branch.Else, 2)
}

func TestNestedBlockExpressionAsBlockTail(t *testing.T) {
	program := parseBlockProgram("val x = { { 3 } };")
	declaration := program.Body[0].(*ast.VariableDeclaration)
	block := declaration.Init.(*ast.Block)

	if len(block.Body) != 0 {
		t.Errorf("Body length = %d, want 0", len(block.Body))
	}
	nested, ok := block.Value.(*ast.Block)
	if !ok {
		t.Fatalf("Value = %T, want *ast.Block", block.Value)
	}
	assertIntTail(t, nested, 3)
}

func TestMatchExpressionAsBlockTail(t *testing.T) {
	program := parseBlockProgram("val x = { match value { 0 => 1, _ => 2 } };")
	declaration := program.Body[0].(*ast.VariableDeclaration)
	block := declaration.Init.(*ast.Block)

	if len(block.Body) != 0 {
		t.Errorf("Body length = %d, want 0", len(block.Body))
	}
	match, ok := block.Value.(*ast.Match)
	if !ok {
		t.Fatalf("Value = %T, want *ast.Match", block.Value)
	}
	if len(match.Arms) != 2 {
		t.Errorf("match arm count = %d, want 2", len(match.Arms))
	}
}

func TestStructuralExpressionsBeforeTailRemainStatements(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "if", source: "{ if ready { work(); } final }"},
		{name: "match", source: "{ match ready { _ => { work(); } } final }"},
		{name: "block", source: "{ { work(); } final }"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			block := parseBlockProgram(test.source).Body[0].(*ast.Block)
			if len(block.Body) != 1 {
				t.Fatalf("Body length = %d, want 1", len(block.Body))
			}
			value, ok := block.Value.(*ast.IdentifierLiteral)
			if !ok || value.Value != "final" {
				t.Errorf("Value = %#v, want identifier final", block.Value)
			}
		})
	}
}

func TestInspectVisitsGenericQualifiedTailCall(t *testing.T) {
	program := parseBlockProgram("{ before(); boxes::Box<i32>::of(42) }")
	block := program.Body[0].(*ast.Block)

	var calls []string
	ast.Inspect(block, func(node ast.Node) bool {
		if call, ok := node.(*ast.FunctionCall); ok {
			calls = append(calls, call.Path.Dotify())
		}
		return true
	})

	want := []string{"before", "boxes.Box<i32>.of"}
	if !reflect.DeepEqual(calls, want) {
		t.Errorf("visited calls = %v, want %v", calls, want)
	}
}

func TestStatementIfDoesNotConsumeFollowingIdentifier(t *testing.T) {
	program := parseBlockProgram("if ready { work(); } finished;")

	if len(program.Body) != 2 {
		t.Fatalf("program Body length = %d, want 2", len(program.Body))
	}
	branch, ok := program.Body[0].(*ast.If)
	if !ok {
		t.Fatalf("Body[0] = %T, want *ast.If", program.Body[0])
	}
	if len(branch.Then.Body) != 1 {
		t.Errorf("then Body length = %d, want 1", len(branch.Then.Body))
	}
	identifier, ok := program.Body[1].(*ast.IdentifierLiteral)
	if !ok || identifier.Value != "finished" {
		t.Errorf("Body[1] = %#v, want identifier finished", program.Body[1])
	}
}
