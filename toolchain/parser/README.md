# Parser

**Parser** reads lexer tokens and builds an `ast.Program`. It is the second compiler stage, and its output goes to module resolution and semantic analysis.

Syntax is split by construct: functions, structs, interfaces, enums, loops, imports and so on. `parser.go` contains the shared token-cursor helpers.
