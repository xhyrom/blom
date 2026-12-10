package tests

import (
	"blom/ast"
	"blom/parser"
	"testing"
)

func TestNamedAndDefaultArguments(t *testing.T) {
	program := parser.New("test.blom").AST("test.blom", `
fun connect(host: string, port: i32 = 8080, timeout: i64 = 30 * 1000) {}

fun @public main() {
    connect("localhost");
    connect("localhost", timeout: 5);
    connect(timeout: 5, host: "server");
}
`)

	declaration := program.Body[0].(*ast.FunctionDeclaration)
	if declaration.Params[0].Default != nil {
		t.Fatal("host must be required")
	}
	if declaration.Params[1].Default == nil || declaration.Params[2].Default == nil {
		t.Fatal("port and timeout must have default expressions")
	}

	for i := range 3 {
		call := program.Body[1].(*ast.FunctionDeclaration).Block.Body[i].(*ast.FunctionCall)
		if len(call.ArgNames) != len(call.Args) {
			t.Fatalf("call %d has %d names for %d arguments", i, len(call.ArgNames), len(call.Args))
		}
		if i == 0 && call.ArgNames[0] != nil {
			t.Fatal("the first argument is positional")
		}
	}

	second := program.Body[1].(*ast.FunctionDeclaration).Block.Body[1].(*ast.FunctionCall)
	if second.ArgNames[0] != nil || second.ArgNames[1] == nil || second.ArgNames[1].Value != "timeout" {
		t.Fatalf("unexpected second call names: %#v", second.ArgNames)
	}
	third := program.Body[1].(*ast.FunctionDeclaration).Block.Body[2].(*ast.FunctionCall)
	if third.ArgNames[0].Value != "timeout" || third.ArgNames[1].Value != "host" {
		t.Fatalf("unexpected third call names: %#v", third.ArgNames)
	}
}
