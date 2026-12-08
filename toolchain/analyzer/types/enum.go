package types

import (
	"blom/ast"
	"blom/debug"
	"blom/tokens"
	"fmt"
	"strings"
	"unicode"
)

// Enums are structs with variants; a value is one variant with its fields.
// Variants are constructed like functions (`Shape::Circle(1.0)`) or named
// (`Direction::North`); the variants of the prelude's Option and Result can
// be used without their type (`Some(5)`, `None`, `Ok(x)`, `Err(e)`).
//
// Type arguments of a generic enum are inferred from the fields when
// possible. Otherwise (`None`, `Err("no")`) the constructor has an open type
// (the enum without arguments) which takes the type expected where the
// value goes: a declared variable, a parameter, a return value.

var preludeEnums = []string{"std.option.Option", "std.result.Result"}

// enumDeclaration returns the declaration (template for generic enums) of
// the enum called name, or nil.
func (a *TypeAnalyzer) enumDeclaration(name string) *ast.StructDeclaration {
	if template, ok := a.Templates.structs[name]; ok && template.IsEnum() {
		return template
	}

	if declaration, ok := a.StructManager.Get(ast.StructType{Name: name}); ok && declaration.IsEnum() {
		return declaration
	}

	return nil
}

// variantOf finds the variant a path names: `Shape::Circle`, `Option<T>::None`
// or, for the prelude's enums, just `Some`.
func (a *TypeAnalyzer) variantOf(path ast.Path) (*ast.StructDeclaration, ast.StructType, int, bool) {
	name := path.Last().Value

	if len(path.Segments) >= 2 {
		typePath := ast.Path{Segments: path.Segments[:len(path.Segments)-1]}
		declaration := a.enumDeclaration(typePath.Plain())
		if declaration == nil {
			return nil, ast.StructType{}, 0, false
		}

		index, ok := declaration.Variant(name)
		if !ok {
			dbg := debug.NewSourceLocationFromNode(a.Source, &path)
			dbg.ThrowError(
				fmt.Sprintf("Enum '%s' has no variant '%s'", displayName(typePath.Plain()), name),
				true,
				debug.NewHint("Its variants: "+variantNames(declaration), ""),
			)
		}

		args := typePath.Last().TypeArgs
		return declaration, ast.StructType{Name: typePath.Plain(), Args: ast.InternTypeArgs(args)}, index, true
	}

	if _, isVariable := a.Scopes.GetValue(name); isVariable {
		return nil, ast.StructType{}, 0, false
	}
	if len(a.FunctionManager.GetAll(path.Dotify())) > 0 {
		return nil, ast.StructType{}, 0, false
	}

	for _, enum := range preludeEnums {
		declaration := a.enumDeclaration(enum)
		if declaration == nil {
			continue
		}
		if index, ok := declaration.Variant(name); ok {
			return declaration, ast.StructType{Name: enum}, index, true
		}
	}

	return nil, ast.StructType{}, 0, false
}

// constructVariant types a variant constructor: a call with field values,
// or a unit variant.
func (a *TypeAnalyzer) constructVariant(at ast.Node, path ast.Path, args []ast.Node) (*ast.VariantRef, ast.Type, bool) {
	declaration, enum, index, ok := a.variantOf(path)
	if !ok {
		return nil, nil, false
	}

	variant := declaration.Variants[index]
	name := displayName(enum.Name) + "::" + variant.Name.Value

	if len(args) != len(variant.Fields) {
		dbg := debug.NewSourceLocationFromNode(a.Source, at)
		if len(variant.Fields) > 0 && len(args) == 0 {
			dbg.ThrowError(
				fmt.Sprintf("Variant '%s' holds %d value(s)", name, len(variant.Fields)),
				true,
				debug.NewHint(fmt.Sprintf("Write %s(...)", variant.Name.Value), ""),
			)
		}
		dbg.ThrowError(fmt.Sprintf("Variant '%s' holds %d value(s), but got %d", name, len(variant.Fields), len(args)), true)
	}

	argTypes := make([]ast.Type, len(args))
	for i, arg := range args {
		argTypes[i] = a.analyzeExpression(arg)
	}

	// infer missing type arguments from the fields
	inferredFromLiterals := false
	if declaration.IsGeneric() && !enum.IsGeneric() {
		params := setOfNames(declaration.TypeParams)
		bound := make(ast.Substitution)
		fromLiteral := make(map[string]bool)
		for i, field := range variant.Fields {
			unify(field, argTypes[i], params, bound, fromLiteral, isNumericLiteral(args[i]))
		}

		if len(bound) == len(declaration.TypeParams) {
			inferred := make([]ast.Type, len(declaration.TypeParams))
			for i, param := range declaration.TypeParams {
				inferred[i] = bound[param]
			}
			enum = ast.StructType{Name: enum.Name, Args: ast.InternTypeArgs(inferred)}
			for _, literal := range fromLiteral {
				inferredFromLiterals = inferredFromLiterals || literal
			}
		}
	}

	ref := &ast.VariantRef{Type: enum, Index: index}

	// an open type: checked when it gets its type from the context
	if declaration.IsGeneric() && !enum.IsGeneric() {
		a.openVariants[ref] = openVariant{args: args, at: at}
		return ref, enum, true
	}

	a.checkVariantFields(ref, args, argTypes, at)

	// type arguments inferred from untyped literals (`Some(5)`) still adapt
	// to the context (`Option<i64>`)
	if inferredFromLiterals {
		a.openVariants[ref] = openVariant{args: args, at: at}
	}
	return ref, enum, true
}

// openVariant is a variant constructor whose type arguments the context
// may still decide.
type openVariant struct {
	args []ast.Node
	at   ast.Node
}

// checkOpenVariants reports constructors that never got their type
// arguments.
func (a *TypeAnalyzer) checkOpenVariants() {
	for ref, open := range a.openVariants {
		if a.isOpenEnum(ref.Type) {
			a.cantInfer(ref.Type, open.at)
		}
	}
}

// checkVariantFields checks the values of a variant against its fields.
func (a *TypeAnalyzer) checkVariantFields(ref *ast.VariantRef, args []ast.Node, argTypes []ast.Type, at ast.Node) bool {
	declaration, ok := a.lookupStruct(ref.Type, at)
	if !ok {
		return false
	}

	variant := declaration.Variants[ref.Index]
	for i, field := range variant.Fields {
		if argTypes == nil {
			argTypes = make([]ast.Type, len(args))
			for j, arg := range args {
				argTypes[j] = a.analyzeExpression(arg)
			}
		}

		if !a.isAssignable(args[i], argTypes[i], field) {
			dbg := debug.NewSourceLocationFromNode(a.Source, args[i])
			dbg.ThrowError(
				fmt.Sprintf("'%s::%s' holds a '%s', but got '%s'", ref.Type, variant.Name.Value, field, argTypes[i]),
				true,
			)
		}
	}

	return true
}

// adoptVariant gives an open variant constructor (like `None`) the type the
// context expects, if it is an instance of the same enum.
func (a *TypeAnalyzer) adoptVariant(value ast.Node, from ast.Type, to ast.Type) bool {
	open, ok := from.(ast.StructType)
	target, isStruct := to.(ast.StructType)
	if !ok || !isStruct || !target.IsGeneric() || open.Name != target.Name || open.Equal(target) {
		return false
	}

	// every normally completing path through a compound value must adopt the
	// target before the compound expression itself can take that type.
	switch value := unwrapGroup(value).(type) {
	case *ast.Match:
		for i, arm := range value.Arms {
			if !normallyCompletes(arm.Body) || value.ArmTypes[i] == nil || value.ArmTypes[i].Equal(target) {
				continue
			}
			if !a.adoptVariant(arm.Body, value.ArmTypes[i], target) {
				return false
			}
			value.ArmTypes[i] = target
		}
		value.Type = target
		return true
	case *ast.If:
		for _, branch := range []*ast.Block{value.Then, value.Else} {
			if branch == nil || !normallyCompletes(branch) || branch.Type == nil || branch.Type.Equal(target) {
				continue
			}
			if !a.adoptVariant(branch, branch.Type, target) {
				return false
			}
		}
		value.Type = target
		return true
	case *ast.Block:
		if value.Value == nil || !normallyCompletes(value) {
			return false
		}
		if value.Type == nil || value.Type.Equal(target) {
			value.Type = target
			return true
		}
		if !a.adoptVariant(value.Value, value.Type, target) {
			return false
		}
		value.Type = target
		return true
	}

	ref := variantRef(value)
	if ref == nil {
		return false
	}

	pending, isOpen := a.openVariants[ref]
	if !isOpen {
		return false
	}

	// the fields must fit the target before it is adopted
	declaration := a.enumDeclaration(target.Name)
	substitution := bind(declaration.TypeParams, target.Args.List())
	for i, field := range declaration.Variants[ref.Index].Fields {
		arg := pending.args[i]
		if !a.isAssignable(arg, a.analyzeExpression(arg), substitution.Apply(field)) {
			return false
		}
	}

	ref.Type = target
	return a.checkVariantFields(ref, pending.args, nil, value)
}

func unwrapGroup(node ast.Node) ast.Node {
	if group, ok := node.(*ast.GroupedExpression); ok {
		return unwrapGroup(group.Expression)
	}
	return node
}

// variantRef returns the variant a value expression constructs, or nil.
func variantRef(node ast.Node) *ast.VariantRef {
	switch node := node.(type) {
	case *ast.FunctionCall:
		return node.Variant
	case *ast.Path:
		return node.Variant
	case *ast.IdentifierLiteral:
		return node.Variant
	case *ast.GroupedExpression:
		return variantRef(node.Expression)
	}
	return nil
}

// isOpenEnum reports whether t is a generic enum without type arguments,
// the type of a constructor that couldn't infer them.
func (a *TypeAnalyzer) isOpenEnum(t ast.Type) bool {
	named, ok := t.(ast.StructType)
	return ok && !named.IsGeneric() && a.Templates.IsStruct(named.Name)
}

func (a *TypeAnalyzer) cantInfer(t ast.Type, at ast.Node) {
	dbg := debug.NewSourceLocationFromNode(a.Source, at)
	dbg.ThrowError(
		fmt.Sprintf("Can't infer the type arguments of '%s' here", localTypeName(t)),
		true,
		debug.NewHint(fmt.Sprintf("Declare the type (val x: %s<...> = ...) or write it out: %s<...>::Variant", localTypeName(t), localTypeName(t)), ""),
	)
}

func variantNames(declaration *ast.StructDeclaration) string {
	names := make([]string, len(declaration.Variants))
	for i, variant := range declaration.Variants {
		names[i] = variant.Name.Value
	}
	return strings.Join(names, ", ")
}

// analyzeMatch types a match: the patterns against the value, the arms'
// results, and that every value is handled.
func (a *TypeAnalyzer) analyzeMatch(match *ast.Match) ast.Type {
	valueType := a.analyzeExpression(match.Value)
	if a.isOpenEnum(valueType) {
		a.cantInfer(valueType, match.Value)
	}

	var enum *ast.StructDeclaration
	if named, ok := valueType.(ast.StructType); ok {
		if declaration, found := a.lookupStruct(named, match.Value); found && declaration.IsEnum() {
			enum = declaration
		}
	}

	var result ast.Type
	var resultArm ast.Node
	producesValue := true
	match.ArmTypes = make([]ast.Type, len(match.Arms))

	for i, arm := range match.Arms {
		a.Scopes.Append()

		for _, pattern := range arm.Patterns {
			a.analyzePattern(pattern, valueType, len(arm.Patterns) > 1)
		}

		if arm.Guard != nil {
			if t := a.analyzeExpression(arm.Guard); t != ast.Boolean {
				dbg := debug.NewSourceLocationFromNode(a.Source, arm.Guard)
				dbg.ThrowError(fmt.Sprintf("A guard must be a 'bool', but got '%s'", t), true)
			}
		}

		bodyType := a.analyzeExpression(arm.Body)

		a.Scopes.Pop()
		match.ArmTypes[i] = bodyType

		if !normallyCompletes(arm.Body) {
			continue
		}

		switch {
		case bodyType == ast.Void:
			producesValue = false
		case result == nil:
			result, resultArm = bodyType, arm.Body
		default:
			joined, ok := a.joinBranchTypes(resultArm, result, arm.Body, bodyType)
			if !ok {
				producesValue = false
				match.Type = ast.Void
				continue
			}
			if joined != result {
				result, resultArm = joined, arm.Body
			}
		}
	}

	a.checkCoverage(match, valueType, enum)

	if !producesValue || result == nil {
		match.Type = ast.Void
		return ast.Void
	}

	// open constructors in other normally completing arms take the match's type
	for i, arm := range match.Arms {
		if normallyCompletes(arm.Body) && !match.ArmTypes[i].Equal(result) && a.adoptVariant(arm.Body, match.ArmTypes[i], result) {
			match.ArmTypes[i] = result
		}
	}

	match.Type = result
	return result
}

// analyzeVariantValue types a name used as a value that may be a unit
// variant: `None`, `Direction::North`.
func (a *TypeAnalyzer) analyzeVariantValue(node ast.Node, path ast.Path, ref **ast.VariantRef) (ast.Type, bool) {
	if *ref != nil {
		return (*ref).Type, true
	}

	variant, t, ok := a.constructVariant(node, path, nil)
	if !ok {
		return nil, false
	}

	*ref = variant
	return t, true
}

// unitEnumEquality lowers `==` and `!=` on enums whose variants hold no
// values (and that declare no equals method) to comparing the variants.
func (a *TypeAnalyzer) unitEnumEquality(expression *ast.BinaryExpression, left ast.Type, right ast.Type) (ast.Node, bool) {
	named, ok := left.(ast.StructType)
	if !ok || !left.Equal(right) || (expression.Operator != tokens.Equals && expression.Operator != tokens.NotEquals) {
		return nil, false
	}

	declaration, found := a.lookupStruct(named, expression)
	if !found || !declaration.IsEnum() || len(a.methodsOf(left, "equals")) > 0 {
		return nil, false
	}

	for _, variant := range declaration.Variants {
		if len(variant.Fields) > 0 {
			return nil, false
		}
	}

	tag := func(value ast.Node) ast.Node {
		loc := value.Location()
		return &ast.MethodCall{
			Callee:  &ast.Field{Base: value, Member: &ast.IdentifierLiteral{Value: "variant", Loc: loc}, Loc: loc},
			Builtin: "variant",
			Loc:     loc,
		}
	}

	return &ast.BinaryExpression{Left: tag(expression.Left), Operator: expression.Operator, Right: tag(expression.Right), Loc: expression.Loc}, true
}

// analyzePattern checks a pattern against the type it matches and declares
// its bindings.
func (a *TypeAnalyzer) analyzePattern(pattern *ast.Pattern, t ast.Type, alternative bool) {
	var enum *ast.StructDeclaration
	if named, ok := t.(ast.StructType); ok {
		if declaration, found := a.lookupStruct(named, nil); found && declaration.IsEnum() {
			enum = declaration
		}
	}

	switch pattern.Kind {
	case ast.WildcardPattern:
		return
	case ast.LiteralPattern:
		literalType := a.analyzeExpression(pattern.Literal)
		if !a.isAssignable(pattern.Literal, literalType, t) {
			dbg := debug.NewSourceLocationFromNode(a.Source, pattern.Literal)
			dbg.ThrowError(fmt.Sprintf("A '%s' pattern can't match a '%s'", literalType, t), true)
		}
		return
	case ast.NamePattern:
		name := pattern.Name()
		if enum != nil {
			if index, ok := enum.Variant(name); ok {
				if len(enum.Variants[index].Fields) > 0 {
					dbg := debug.NewSourceLocationFromNode(a.Source, &pattern.Path)
					dbg.ThrowError(
						fmt.Sprintf("Variant '%s' holds values", name),
						true,
						debug.NewHint(fmt.Sprintf("Match them, or ignore them with %s(_)", name), ""),
					)
				}
				pattern.Variant = index
				return
			}
			if unicode.IsUpper([]rune(name)[0]) {
				a.unknownVariant(pattern, t, enum)
			}
		}

		if alternative {
			dbg := debug.NewSourceLocationFromNode(a.Source, &pattern.Path)
			dbg.ThrowError("Patterns separated by '|' can't bind names", true)
		}

		pattern.Binding = true
		a.Scopes.Set(name, &Variable{Type: t})
		return
	case ast.VariantPattern:
		if enum == nil {
			dbg := debug.NewSourceLocationFromNode(a.Source, &pattern.Path)
			dbg.ThrowError(fmt.Sprintf("A variant pattern needs an enum, but the value is a '%s'", t), true)
		}

		index, ok := enum.Variant(pattern.Name())
		if !ok {
			a.unknownVariant(pattern, t, enum)
		}

		fields := enum.Variants[index].Fields
		if len(pattern.Fields) != len(fields) {
			dbg := debug.NewSourceLocationFromNode(a.Source, &pattern.Path)
			dbg.ThrowError(fmt.Sprintf("Variant '%s' holds %d value(s), but the pattern has %d", pattern.Name(), len(fields), len(pattern.Fields)), true)
		}

		pattern.Variant = index
		for i, field := range pattern.Fields {
			a.analyzePattern(field, fields[i], alternative)
		}
	}
}

func (a *TypeAnalyzer) unknownVariant(pattern *ast.Pattern, t ast.Type, enum *ast.StructDeclaration) {
	dbg := debug.NewSourceLocationFromNode(a.Source, &pattern.Path)
	dbg.ThrowError(
		fmt.Sprintf("Enum '%s' has no variant '%s'", t, pattern.Name()),
		true,
		debug.NewHint("Its variants: "+variantNames(enum), ""),
	)
}

// checkCoverage reports values no arm handles, naming one of them.
func (a *TypeAnalyzer) checkCoverage(match *ast.Match, t ast.Type, enum *ast.StructDeclaration) {
	var rows [][]*ast.Pattern
	for _, arm := range match.Arms {
		// a guard may fail, so its arm covers nothing for sure
		if arm.Guard != nil {
			continue
		}
		for _, pattern := range arm.Patterns {
			rows = append(rows, []*ast.Pattern{pattern})
		}
	}

	witness := a.uncovered(rows, []ast.Type{t})
	if witness == nil {
		return
	}

	dbg := debug.NewSourceLocationFromNode(a.Source, match)
	if witness[0] == "_" {
		dbg.ThrowError(
			fmt.Sprintf("This match doesn't handle every '%s'", t),
			true,
			debug.NewHint("Add an arm for the rest: _ => ...", ""),
		)
	}
	dbg.ThrowError(
		fmt.Sprintf("This match doesn't handle %s", witness[0]),
		true,
		debug.NewHint(fmt.Sprintf("Add %s => ..., or _ => ... for the rest", witness[0]), ""),
	)
}

// uncovered returns a row of values (one per column of types) that no row
// of patterns matches, or nil when the rows match everything. It is the
// usual pattern matrix algorithm: split the first column by the variants
// of its type and check each part.
func (a *TypeAnalyzer) uncovered(rows [][]*ast.Pattern, types []ast.Type) []string {
	if len(types) == 0 {
		if len(rows) > 0 {
			return nil
		}
		return []string{}
	}

	t, rest := types[0], types[1:]
	constructors := a.constructorsOf(t)

	if constructors == nil {
		// infinitely many values: only catch-all patterns cover them
		var defaults [][]*ast.Pattern
		for _, row := range rows {
			if catchesAll(row[0]) {
				defaults = append(defaults, row[1:])
			}
		}
		if witness := a.uncovered(defaults, rest); witness != nil {
			return append([]string{"_"}, witness...)
		}
		return nil
	}

	for _, constructor := range constructors {
		var specialized [][]*ast.Pattern
		for _, row := range rows {
			if fields, ok := specialize(row[0], constructor); ok {
				specialized = append(specialized, append(fields, row[1:]...))
			}
		}

		witness := a.uncovered(specialized, append(append([]ast.Type{}, constructor.fields...), rest...))
		if witness == nil {
			continue
		}

		name := constructor.name
		if len(constructor.fields) > 0 {
			name += "(" + strings.Join(witness[:len(constructor.fields)], ", ") + ")"
		}
		return append([]string{name}, witness[len(constructor.fields):]...)
	}

	return nil
}

// constructor is one way to build a value: a variant or a bool literal.
type constructor struct {
	name    string
	variant int
	boolean *bool
	fields  []ast.Type
}

// constructorsOf lists the constructors of t, or nil when it has too many
// values to list.
func (a *TypeAnalyzer) constructorsOf(t ast.Type) []constructor {
	if t == ast.Boolean {
		yes, no := true, false
		return []constructor{{name: "true", boolean: &yes}, {name: "false", boolean: &no}}
	}

	named, ok := t.(ast.StructType)
	if !ok {
		return nil
	}
	declaration, found := a.lookupStruct(named, nil)
	if !found || !declaration.IsEnum() {
		return nil
	}

	result := make([]constructor, len(declaration.Variants))
	for i, variant := range declaration.Variants {
		result[i] = constructor{name: variant.Name.Value, variant: i, fields: variant.Fields}
	}
	return result
}

// catchesAll reports whether a pattern matches every value of its type.
func catchesAll(pattern *ast.Pattern) bool {
	return pattern.Kind == ast.WildcardPattern || (pattern.Kind == ast.NamePattern && pattern.Binding)
}

// specialize returns the patterns of the fields when pattern can match a
// value built by constructor.
func specialize(pattern *ast.Pattern, constructor constructor) ([]*ast.Pattern, bool) {
	if catchesAll(pattern) {
		fields := make([]*ast.Pattern, len(constructor.fields))
		for i := range fields {
			fields[i] = &ast.Pattern{Kind: ast.WildcardPattern}
		}
		return fields, true
	}

	if constructor.boolean != nil {
		literal, ok := pattern.Literal.(*ast.BooleanLiteral)
		return nil, ok && literal.Value == *constructor.boolean
	}

	switch pattern.Kind {
	case ast.NamePattern, ast.VariantPattern:
		return pattern.Fields, pattern.Variant == constructor.variant
	}
	return nil, false
}
