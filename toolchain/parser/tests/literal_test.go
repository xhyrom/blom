package tests

import (
	"blom/ast"
	"blom/parser"
	"blom/tokens"
	"reflect"
	"testing"

	"github.com/gookit/goutil/dump"
)

func TestLiterals(t *testing.T) {
	at := func(column uint64) tokens.Location {
		return tokens.Location{Row: 1, Column: column, File: "test.blom"}
	}

	tests := []struct {
		source string
		want   ast.Node
	}{
		{"i32;", &ast.IdentifierLiteral{Value: "i32", Loc: at(1)}},
		{"_hidden;", &ast.IdentifierLiteral{Value: "_hidden", Loc: at(1)}},
		{"'a';", &ast.CharLiteral{Value: 'a', Loc: at(1)}},
		{"\"a\";", &ast.StringLiteral{Value: "a", Loc: at(1)}},
		{"1;", &ast.IntLiteral{Value: 1, Loc: at(1)}},
		{"  1_000;", &ast.IntLiteral{Value: 1000, Loc: at(3)}},
		{"0xff;", &ast.IntLiteral{Value: 255, Loc: at(1)}},
		{"0b101;", &ast.IntLiteral{Value: 5, Loc: at(1)}},
		{"0o17;", &ast.IntLiteral{Value: 15, Loc: at(1)}},
		{"1e3;", &ast.IntLiteral{Value: 1000, Loc: at(1)}},
		{"1.5;", &ast.FloatLiteral{Value: 1.5, Loc: at(1)}},
		{"2.5e-3;", &ast.FloatLiteral{Value: 0.0025, Loc: at(1)}},
		{"true;", &ast.BooleanLiteral{Value: true, Loc: at(1)}},
		{"false;", &ast.BooleanLiteral{Value: false, Loc: at(1)}},
	}

	for _, test := range tests {
		t.Run(test.source, func(t *testing.T) {
			program := *parser.New("test.blom").AST("test.blom", test.source)
			expected := ast.Program{Body: []ast.Node{test.want}}

			if !reflect.DeepEqual(program, expected) {
				t.Errorf("expected %v, got %v", dump.Format(expected), dump.Format(program))
			}
		})
	}
}
