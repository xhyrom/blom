package tests

import (
	"blom/ast"
	"blom/parser"
	"testing"
)

func TestDeferFunctionCall(t *testing.T) {
	program := parser.New("test.blom").AST("test.blom", "defer cleanup();\ncleanup();")
	if len(program.Body) != 2 {
		t.Fatalf("got %d statements, want 2", len(program.Body))
	}

	statement, ok := program.Body[0].(*ast.Defer)
	if !ok {
		t.Fatalf("first statement is %T, want *ast.Defer", program.Body[0])
	}
	if _, ok := statement.Body.(*ast.FunctionCall); !ok {
		t.Errorf("defer body is %T, want *ast.FunctionCall", statement.Body)
	}
	if _, ok := program.Body[1].(*ast.FunctionCall); !ok {
		t.Errorf("following statement is %T, want *ast.FunctionCall", program.Body[1])
	}
}

func TestDeferBlock(t *testing.T) {
	program := parser.New("test.blom").AST("test.blom", "defer { cleanup(); }\ncleanup();")
	if len(program.Body) != 2 {
		t.Fatalf("got %d statements, want 2", len(program.Body))
	}

	statement, ok := program.Body[0].(*ast.Defer)
	if !ok {
		t.Fatalf("first statement is %T, want *ast.Defer", program.Body[0])
	}
	if _, ok := statement.Body.(*ast.Block); !ok {
		t.Errorf("defer body is %T, want *ast.Block", statement.Body)
	}
	if _, ok := program.Body[1].(*ast.FunctionCall); !ok {
		t.Errorf("following statement is %T, want *ast.FunctionCall", program.Body[1])
	}
}
