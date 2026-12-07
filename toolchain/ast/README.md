# AST

**AST** defines the syntax tree shared by the parser and all later compiler stages. Nodes carry a `NodeKind` and source location; `types.go` describes Blom types.

`walk.go` contains tree traversal helpers. A new node kind usually needs both a constant in `ast.go` and traversal support.
