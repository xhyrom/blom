; Scopes

[
  (function_definition)
  (block)
  (for_statement)
] @local.scope

; Definitions

(parameter
  name: (identifier) @local.definition)

(variable_declaration
  name: (identifier) @local.definition)

; References

(identifier) @local.reference
