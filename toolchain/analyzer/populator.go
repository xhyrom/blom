package analyzer

import (
	"blom/ast"
	"blom/debug"
	"fmt"
)

func (a *Analyzer) populate() {
	for _, statement := range a.Program.Body {
		switch statement := statement.(type) {
		case *ast.FunctionDeclaration:
			a.populateFunction(statement)
		case *ast.StructDeclaration:
			a.populateStruct(statement)
		case *ast.InterfaceDeclaration:
			// collected by the type analyzer
		default:
			dbg := debug.NewSourceLocationAt(a.Source, statement.Location())
			dbg.ThrowError(
				"Only functions and structs can be declared at the top level",
				true,
			)
		}
	}

	if !a.FunctionManager.Has("main") {
		dbg := debug.NewSourceLocation(a.Source, 1, 1)
		dbg.ThrowError(
			"A public 'main' function is required as the program's entry point.",
			true,
			debug.NewHint(
				"Add a public function called 'main' to your program",
				"fun @public main() {}\n",
			),
		)
	}
}

func (a *Analyzer) populateFunction(statement *ast.FunctionDeclaration) {
	if statement.IsGeneric() {
		if statement.Path.Plain() == "main" {
			dbg := debug.NewSourceLocationFromNode(a.Source, statement)
			dbg.ThrowError("'main' can't be generic", true)
		}

		a.Templates.AddFunction(statement)
		return
	}

	fun, exists := a.FunctionManager.GetByDeclaration(statement)

	if exists {
		dbg := debug.NewSourceLocationAt(a.Source, statement.Location())
		dbg.ThrowError(
			fmt.Sprintf(
				"Function '%s' has already been declared at line %d",
				statement.Path.Dotify(),
				fun.Location().Row,
			),
			true,
			debug.NewHint(
				"Consider renaming the function to avoid conflicts.",
				"",
			),
		)
	}

	if statement.Path.Dotify() == "main" && !statement.HasAnnotation(ast.Public) {
		dbg := debug.NewSourceLocation(a.Source, statement.Location().Row, statement.Location().Column-4)
		dbg.ThrowError(
			"The 'main' function must be declared as public since it's the program's entry point.",
			true,
			debug.NewHint(
				"Add the '@public' annotation to the function declaration.",
				" @public",
			),
		)
	}

	// a @nomangle function keeps its plain name, so it can't be overloaded
	if statement.HasAnnotation(ast.NoMangle) && len(a.FunctionManager.GetAll(statement.Path.Dotify())) > 0 {
		dbg := debug.NewSourceLocationFromNode(a.Source, statement)
		dbg.ThrowError(fmt.Sprintf("'%s' can't be overloaded: it is @nomangle", statement.Path.Dotify()), true)
	}

	if statement.HasAnnotation(ast.Infix) && len(statement.Params) != 2 {
		dbg := debug.NewSourceLocationFromNode(a.Source, statement)
		dbg.ThrowError(
			fmt.Sprintf("Infix function '%s' must take exactly two parameters", statement.Path.Dotify()),
			true,
		)
	}

	a.FunctionManager.Register(statement)
	a.StructManager.RegisterMethod(statement)
}

func (a *Analyzer) populateStruct(statement *ast.StructDeclaration) {
	if statement.IsGeneric() {
		if a.Templates.IsStruct(statement.Path.Plain()) {
			dbg := debug.NewSourceLocationFromNode(a.Source, statement)
			dbg.ThrowError(fmt.Sprintf("Struct '%s' has already been declared", statement.Type()), true)
		}

		a.Templates.AddStruct(statement)
		return
	}

	if existing, exists := a.StructManager.Get(statement.Type()); exists {
		dbg := debug.NewSourceLocationFromNode(a.Source, statement)
		dbg.ThrowError(
			fmt.Sprintf("Struct '%s' has already been declared at line %d", statement.Type(), existing.Location().Row),
			true,
		)
	}

	a.StructManager.Register(statement)
}
