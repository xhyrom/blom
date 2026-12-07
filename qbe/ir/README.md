# QBE IR

**QBE IR** models QBE's intermediate language in Go and renders it as text accepted by the `qbe` executable. It covers types, values, instructions, blocks, functions, data and complete modules.

The `Builder` allocates temporaries and labels and helps generate function bodies. Structural misuse panics: it signals a compiler bug rather than invalid user input.
