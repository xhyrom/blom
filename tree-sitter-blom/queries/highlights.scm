; Patterns go from the most general to the most specific: when several
; patterns capture the same node, the last one wins.

; Identifiers

(identifier) @variable

(type_identifier) @type

(primitive_type) @type.builtin

(field_identifier) @property

; Uppercase names are structs: `Vec2::new`, `Vec2::length`
((identifier) @type
  (#match? @type "^[A-Z]"))

((identifier) @variable.builtin
  (#eq? @variable.builtin "self"))

(parameter
  name: (identifier) @variable.parameter)

(for_in_statement
  index: (identifier) @variable)

(for_in_statement
  value: (identifier) @variable)

(parameter
  name: (identifier) @variable.builtin
  (#eq? @variable.builtin "self"))

(named_argument
  name: (identifier) @variable.parameter)

; Modules

(import_path
  (identifier) @namespace)

(import_declaration
  alias: (identifier) @namespace)

(scoped_identifier
  path: (identifier) @namespace)

(scoped_type_identifier
  path: (identifier) @namespace)

((scoped_identifier
  path: (identifier) @type)
  (#match? @type "^[A-Z]"))

; Functions

(function_definition
  name: (identifier) @function)

(function_definition
  name: (scoped_identifier
    name: (identifier) @function))

(call_expression
  function: (identifier) @function.call)

(call_expression
  function: (scoped_identifier
    name: (identifier) @function.call))

(call_expression
  function: (field_expression
    field: (field_identifier) @function.method.call))

(infix_call
  function: (identifier) @function.call)

(infix_call
  function: (scoped_identifier
    name: (identifier) @function.call))

; Annotations

(annotation) @attribute

(annotation
  name: (identifier) @attribute)

; Literals

[
  (integer_literal)
  (float_literal)
] @number

[
  (string_literal)
  (char_literal)
] @string

(escape_sequence) @string.escape

; `{expression:spec}` inside a string
(interpolation) @embedded

(format_spec) @string.special

(boolean_literal) @constant.builtin

(comment) @comment

; Keywords

[
  "fun"
  "struct"
  "var"
  "val"
] @keyword

[
  "import"
  "as"
] @keyword

"sizeof" @keyword

[
  "if"
  "else"
] @keyword.conditional

[
  "for"
  "in"
  "while"
  "break"
  "continue"
] @keyword.repeat

"return" @keyword.return

"defer" @keyword

[
  "and"
  "or"
] @keyword.operator

; Operators

[
  "="
  "+="
  "-="
  "*="
  "/="
  "%="
  "&="
  "|="
  "^="
  "<<="
  ">>="
  "+"
  "-"
  "*"
  "%"
  "&"
  "|"
  "^"
  "~"
  "!"
  "<<"
  ">>"
  "&&"
  "||"
  "=="
  "!="
  "<"
  "<="
  ">"
  ">="
  "->"
  ".."
] @operator

(binary_expression
  operator: "/" @operator)

(variadic_parameter) @punctuation.special

; Punctuation

[
  "("
  ")"
  "["
  "]"
  "{"
  "}"
] @punctuation.bracket

[
  "."
  ","
  ":"
  "::"
  ";"
] @punctuation.delimiter

(import_path
  [
    "/"
    "."
  ] @punctuation.delimiter)

(interpolation
  [
    "{"
    ":"
    "}"
  ] @punctuation.special)
