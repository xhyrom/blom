; Definitions

(function_definition
  name: (identifier) @name) @definition.function

(function_definition
  name: (scoped_identifier
    name: (identifier) @name)) @definition.method

(struct_definition
  name: (type_identifier) @name) @definition.class

; References

(call_expression
  function: (identifier) @name) @reference.call

(call_expression
  function: (scoped_identifier
    name: (identifier) @name)) @reference.call

(call_expression
  function: (field_expression
    field: (field_identifier) @name)) @reference.call

(infix_call
  function: (identifier) @name) @reference.call

(infix_call
  function: (scoped_identifier
    name: (identifier) @name)) @reference.call

(struct_expression
  name: (type_identifier) @name) @reference.class

(struct_expression
  name: (scoped_type_identifier
    name: (type_identifier) @name)) @reference.class
