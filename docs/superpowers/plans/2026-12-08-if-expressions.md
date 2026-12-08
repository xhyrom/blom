# If Expressions Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make `if` and standalone blocks value-producing expressions through an optional final expression without a semicolon, with consistent analyzer conversions and QBE control flow.

**Architecture:** Represent the tail explicitly as `ast.Block.Value` and store analyzed result types on blocks and ifs. Analyze and join branches using match-style rules, then compile with an optional result slot, storing only on paths that complete normally.

**Tech Stack:** Go, Blom AST/parser/analyzer/codegen, QBE IL, tree-sitter JavaScript grammar, existing Go and Blom end-to-end tests.

**Spec:** `docs/superpowers/specs/2026-12-08-if-expressions-design.md`

## Global Constraints

- Base is `main` at `15d07eb` on branch `feat/if-expressions`; do not include the separate `feat/defer` work.
- A final `value` without `;` is the block result; final `value;`, empty blocks and blocks without a tail are `void`. Expression-compatible structural `if`, `match`, or block at the final position is a tail; statement use discards its result, avoiding false representation differences between compiler and tree-sitter.
- Functions never return their body tail implicitly. Value-producing `if` needs `else`; no implicit zero.
- Reuse match-style assignment/conversion behavior and generic variant adoption. Do not invent a public `never` type or bidirectional inference redesign.
- `return` still returns from the function; `break`/`continue` still target the nearest loop. Divergent paths do not contribute `void` to the result join and do not store/load results.
- Apply block values consistently to match block arms and ordinary expression contexts.
- Use existing QBE `slot/store/load/convert`; no QBE IR or runtime changes and no new dependencies.
- Preserve function-body parameter scopes, structural statement parsing, `noStructLiteral`, ordinary semicolon behavior and explicit function returns.
- Do not backfill unrelated grammar features that tree-sitter already lacks on main (including a full match grammar); compiler match block arms still receive E2E coverage.
- Keep changes focused and existing-style. Work remains uncommitted until the user-approved PR integration step.

## Review Focus

- **Structural tails:** an `else if` or nested block used as a tail must retain its value without capturing the next statement as an infix call; Task 1 parser tests and Task 3 end-to-end `else if` cases pin this.
- **Divergent branches:** return/break/continue paths must neither force a `void` join nor emit a result store; Task 2 type tests and Task 3 control-flow runtime tests pin this.
- **Resolved tail calls and variants:** qualified/generic calls and `None`/`Some` in tails must survive AST traversal and context adoption; Tasks 1-3 include traversal/variant behavior and concrete outputs.
- **Match pattern scopes:** value-producing block arms must keep pattern bindings scoped correctly and store aggregates by value; Task 3 includes struct and bound-enum block arms.
- **Function/statement behavior:** body tails must not become implicit function returns and previous expression statements must retain mandatory semicolons; Tasks 1, 2 and 3 include syntax and function statement regressions.

---

### Task 1: AST Tail Representation and Parser

**Files:**
- Modify: `toolchain/ast/block.go`, `toolchain/ast/condition.go`, `toolchain/ast/walk.go`
- Modify: `toolchain/parser/block.go`, `toolchain/parser/parser.go`, `toolchain/parser/condition.go`
- Create: `toolchain/parser/tests/block_test.go`, `toolchain/tests/testdata/error_if_expression_missing_semicolon.blom`

**Interfaces:**
- Produces: `ast.Block{Body []ast.Node, Value ast.Node, Type ast.Type, Loc tokens.Location}` and `ast.If.Type ast.Type`.
- Produces: parser behavior that places only a final no-semicolon expression into `Block.Value`; structural statements remain in `Body`. Converting nested `else if` into the synthetic else block's `Value` belongs to Task 2 alongside its analyzer support.

- [ ] **Step 1: Add failing parser tests.** Cover `{ work(); 42 }` (`Body` length 1, `Value` int), `{ 42; }` (`Value == nil`, `Body` length 1), empty blocks, declarations forbidden as tails, `val x = if a { 1 } else { 2 };`, standalone block initializer, and `ast.Inspect` seeing a generic/qualified call in tail. Keep existing structural `else if` assertions out of this task so its statement behavior stays green until Task 2. Add an E2E fixture with a declaration missing its semicolon before a valid tail and a distinctive `Expected semicolon` expectation placed after source.
- [ ] **Step 2: Observe RED before production edits.** Run `go test -count=1 ./parser/tests` and `go test -count=1 ./tests -run 'TestPrograms/error_if_expression_missing_semicolon$'` from `toolchain`; record missing AST fields/current semicolon failures or any false-positive expectation that needs strengthening before code.
- [ ] **Step 3: Implement AST and AST-walk support.** Add `Value`/`Type` metadata without a new node kind. Traversal visits Body then non-nil Value and handles typed nils as appropriate.
- [ ] **Step 4: Implement parser tail handling.** Distinguish a no-semicolon tail immediately before `}` from structural statements and errors. Keep mandatory semicolons on declarations/control statements. Keep statement-leading `if` structural so a following identifier is not consumed as infix syntax. Preserve `noStructLiteral` and the existing Body-based synthetic `else if` representation until Task 2 adds analyzer support for its new tail form.
- [ ] **Step 5: Verify Task 1.** Format changed Go files; run the commands in Step 2 and existing parser tests from `toolchain`, all passing uncached. Do not implement analyzer/codegen yet.

### Task 2: Block/If Analysis and Branch Type Unification

**Files:**
- Modify: `toolchain/analyzer/types/block.go`, `toolchain/analyzer/types/condition.go`, `toolchain/analyzer/types/enum.go`
- Modify: `toolchain/parser/condition.go`, `toolchain/parser/tests/block_test.go`
- Create: `toolchain/analyzer/types/flow.go`
- Create: `toolchain/tests/testdata/error_if_expression_missing_else.blom`
- Create: `toolchain/tests/testdata/error_if_expression_mismatch.blom`
- Create: `toolchain/tests/testdata/error_if_expression_void_branch.blom`

**Interfaces:**
- Consumes: `Block.Value` and `If.Type` from Task 1.
- Produces: `func normallyCompletes(node ast.Node) bool`, analyzer-populated `Block.Type`, `If.Type`, and existing `Match.Type`/`Match.ArmTypes` for value block arms.
- Produces: match-style join logic used by if/match, variant adoption through grouped/if/block tails, and normal-completion information independent of `alwaysReturns`.

- [ ] **Step 1: Add failing parser and analysis tests.** First add parser coverage for `val x = if a { 1 } else if b { 2 } else { 3 };`, asserting that the nested if becomes the synthetic else block's Value. Then add analysis fixtures: missing else uses an inferred `val x = if condition { 42 }`; mismatch uses `i32` and `string`; void branch uses `{ 1; } else { 2 }`. Give each a distinctive exact diagnostic expectation after source, so old void-inference or echoed-source behavior cannot falsely pass. Ensure existing statement `else if` and statement `if` without else remain valid.
- [ ] **Step 2: Observe RED.** Run `go test -count=1 ./tests -run 'TestPrograms/error_if_expression_'` from `toolchain`, including the parser fixture from Task 1 via a separate explicit pattern if needed. Record each failure and prove the expected diagnostic did not already occur.
- [ ] **Step 3: Analyze block values and normal completion.** Analyze Body then Value within one lexical block scope and store actual/void type. Implement conservative structural `normallyCompletes`: Return/Break/Continue do not complete; a value-bearing block completes when its value does; if/match complete whenever an available path completes; existing alwaysReturns behavior remains separate.
- [ ] **Step 4: Join if/match results and reject invalid paths.** Change synthetic `else if` storage from Body to the new tail Value as part of their analyzer support so all existing structural else-if programs remain correct. Analyze condition once in analysis. Require else for a normally producing then branch without else. Join only normally completing branch results in both assignability directions, preserving numeric literals/widening, open variants and actual arm types. Populate If.Type. Extend variant adoption through grouped/if/block tails and enable match block arm result types using the same rules without redesigning general expected-type inference.
- [ ] **Step 5: Verify Task 2 and full analysis regressions.** Format Go files; run all four error patterns uncached plus existing `conditions`, `enums`, `enum_patterns`, `generics`, and scope tests. All expected-success analyses must remain accepted, with codegen-only missing behavior not hidden by changing tests.

### Task 3: QBE Block/If/Match Expression Runtime

**Files:**
- Modify: `toolchain/compiler/codegen/qbe/expression.go`
- Modify: `toolchain/compiler/codegen/qbe/statement.go`
- Modify: `toolchain/compiler/codegen/qbe/enum.go`
- Create: `toolchain/tests/testdata/if_expressions.blom`, `toolchain/tests/testdata/if_expressions.out`
- Create: `toolchain/tests/testdata/if_expression_types.blom`, `toolchain/tests/testdata/if_expression_types.out`
- Create: `toolchain/tests/testdata/if_expression_control.blom`, `toolchain/tests/testdata/if_expression_control.out`

**Interfaces:**
- Consumes: analyzed `Block.Value/Type`, `If.Type`, `Match.Type`, `Match.ArmTypes` and structural normal-completion semantics.
- Produces: internal unified block/if lowering with optional `if.result` slot and existing match result storage for value block arms. Statement use discards results without changing control flow.

- [ ] **Step 1: Add failing runtime programs and literal goldens.** `if_expressions` covers inferred/explicit val and var, assignment, compound assignment, call argument, both arithmetic operand positions, `return if`, nested else-if, standalone block initializer, statement discard, nested qualified/generic calls and side effects proving condition/selected branch run once. `if_expression_types` covers numeric widening in both branch orders, strings, structs, array/slice where match already supports it, Option/Result variant forms and match block arms with statements, pattern binding and struct values. `if_expression_control` covers return in one/both branches, break/continue in loops, void/no-else statements, empty blocks (non-inferred use) and no implicit function-body return. Hand-write exact outputs; do not generate them from current behavior.
- [ ] **Step 2: Observe uncached RED.** From `toolchain`, run `go test -count=1 ./tests -run 'TestPrograms/(if_expressions|if_expression_types|if_expression_control)$'`; failures must directly show old void/codegen behavior, not typo-level fixture errors. Fix fixture syntax only while preserving the intended production break each test names.
- [ ] **Step 3: Implement unified block/if lowering.** Compile Body statements and optional Value in the existing block scope. For non-void If.Type allocate `if.result`; evaluate selected branch once, convert/store on nonterminated paths, jump to common end and load with existing aggregate-aware helpers. Statement paths reuse the same lowering without result storage. Preserve explicit starts of join blocks and never implicitly return function tails.
- [ ] **Step 4: Implement value block arms in match.** Route block arms through block expression lowering using existing pattern scopes. Store only on normal completion and preserve ArmTypes conversions/aggregate copies and existing non-block arm behavior. Avoid opening a second incompatible pattern scope.
- [ ] **Step 5: Verify feature and complete compiler suite.** Format Go files; rerun Step 2 plus all four `error_if_expression_*` tests uncached. From repository root run `moon run toolchain:test`; all current programs and examples must pass.

### Task 4: Tree-sitter, Documentation and Final Verification

**Files:**
- Modify after final structural-tail review finding: `toolchain/parser/block.go`, `toolchain/parser/parser.go`, `toolchain/parser/tests/block_test.go`, `toolchain/analyzer/types/function.go`, `toolchain/compiler/codegen/qbe/codegen.go`, `toolchain/tests/testdata/if_expressions.blom`, `toolchain/tests/testdata/if_expressions.out`
- Modify: `tree-sitter-blom/grammar.js`
- Modify: `tree-sitter-blom/test/corpus/expressions.txt`, `tree-sitter-blom/test/corpus/statements.txt`
- Regenerate: `tree-sitter-blom/src/grammar.json`, `tree-sitter-blom/src/node-types.json`, `tree-sitter-blom/src/parser.c`
- Modify: `README.md`

**Interfaces:**
- Produces: tree-sitter reuse of `if_statement` and `block` in expression positions and optional named `value` field on blocks; compiler/editor semantics otherwise unchanged.
- Produces: README documentation for value tail, `value` versus `value;`, required else, shared branch type and no implicit function return.

- [ ] **Step 1: Add failing compiler and corpus tests.** After direct parser/E2E reproduction, include final structural `val x = { if ready { 1 } else { 2 } };`, `val x = { { 3 } };` and a compiler-only final match value, proving their compiler tails and runtime results as well as tree-sitter `value:` fields. Also cover val/var if expression, standalone block initializer, else-if chain with tail, and an expression ending in `;` remaining a statement rather than `value`. Hand-write AST/S-expression and golden expectations, including fields `condition`, `consequence`, `alternative` and `value` consistently with existing node schema. Do not add a full match grammar solely to parse match tails in tree-sitter.
- [ ] **Step 2: Observe RED then implement aligned parser and grammar tail disambiguation.** Use the compiler and pinned tree-sitter CLI to prove direct structural-tail cases fail before edits. At a final block position, compile expression-compatible structural if/match/block values through existing expression lowering; statement use discards results. Function-body structural if/match/block tails must still be analyzed/emitted as statements (conditions, arms and block bodies execute), while an ordinary expression tail is not implicitly evaluated or returned. Mirror this as tree-sitter value placement using a demonstrated statement/expression disambiguation rather than further isolated static-precedence guesses. Preserve existing statement behavior, if node names and queries; address only concrete struct-expression GLR conflicts shown by tests.
- [ ] **Step 3: Regenerate and verify parser artifacts.** From `tree-sitter-blom`, use `bun install --frozen-lockfile` only if local pinned tooling is absent, then `bun run generate` and `bunx tree-sitter test`. Parse representative valid forms and require no ERROR. Confirm generated schema matches optional block value and expression forms, with stable repeated generation.
- [ ] **Step 4: Update documentation and check editors.** Add a concise README section with valid Blom examples and semantics. Existing if/else highlighting and TextMate patterns require no semantic edits unless focused verification reveals a real regression. Do not bump the Zed mirrored grammar commit before that mirror contains it.
- [ ] **Step 5: Run final complete verification.** Run uncached `go test -count=1 ./...` in `toolchain` and `qbe`, tree-sitter generation/test, `python -m json.tool www/blom-textmate-grammar.json >/dev/null`, and `git diff --check`. Inspect the whole diff for accidental defer work, unrelated edits, missing generated consistency or changes to the approved semantics.
