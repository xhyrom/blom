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
		{"1;", &ast.IntLiteral{Value: 1, Magnitude: 1, Loc: at(1)}},
		{"  1_000;", &ast.IntLiteral{Value: 1000, Magnitude: 1000, Loc: at(3)}},
		{"0xff;", &ast.IntLiteral{Value: 255, Magnitude: 255, Loc: at(1)}},
		{"0b101;", &ast.IntLiteral{Value: 5, Magnitude: 5, Loc: at(1)}},
		{"0o17;", &ast.IntLiteral{Value: 15, Magnitude: 15, Loc: at(1)}},
		{"1e3;", &ast.IntLiteral{Value: 1000, Magnitude: 1000, Loc: at(1)}},
		{"18446744073709551615;", &ast.IntLiteral{Value: -1, Magnitude: 18_446_744_073_709_551_615, Loc: at(1)}},
		{"9223372036854775807e0;", &ast.IntLiteral{Value: 9_223_372_036_854_775_807, Magnitude: 9_223_372_036_854_775_807, Loc: at(1)}},
		{"9007199254740993e0;", &ast.IntLiteral{Value: 9_007_199_254_740_993, Magnitude: 9_007_199_254_740_993, Loc: at(1)}},
		{"1.5e3;", &ast.IntLiteral{Value: 1500, Magnitude: 1500, Loc: at(1)}},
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
