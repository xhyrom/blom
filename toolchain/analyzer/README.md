# Analyzer

**Analyzer** performs semantic analysis after module resolution. It registers declarations, checks types and conversions, selects generic instances, and records the information needed for mangling and code generation.

- `populator.go` registers functions and types before checking.
- `manager/` stores function and struct declarations.
- `types/` contains the type checker, split by language construct.
