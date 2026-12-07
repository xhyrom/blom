# Compiler

**Compiler** connects semantic analysis and code generation. It resolves and merges imports, analyzes the program, mangles symbols and emits QBE IL.

- `resolver/` loads imported modules and qualifies names.
- `mangling/` encodes and decodes symbol names.
- `codegen/` contains the code-generation interface and the QBE backend.
