; Keep in sync with tree-sitter-blom/queries/highlights.scm (adapted to Zed's
; capture names). Patterns go from the most general to the most specific:
; when several patterns capture the same node, the last one wins.

; Identifiers

(identifier) @variable

(type_identifier) @type

(primitive_type) @type.builtin

(field_identifier) @property

; Uppercase names are structs: `Vec2::new`, `Vec2::length`
((identifier) @type
  (#match? @type "^[A-Z]"))

((identifier) @variable.special
  (#eq? @variable.special "self"))

(parameter
  name: (identifier) @variable.parameter)

(parameter
  name: (identifier) @variable.special
  (#eq? @variable.special "self"))

; Modules (themes without a `namespace` style fall back to `variable`)

(import_path
  (identifier) @variable @namespace)

(import_declaration
  alias: (identifier) @variable @namespace)

(scoped_identifier
  path: (identifier) @variable @namespace)

(scoped_type_identifier
  path: (identifier) @variable @namespace)

((scoped_identifier
  path: (identifier) @type)
  (#match? @type "^[A-Z]"))

; Functions

(function_definition
  name: (identifier) @function.definition)

(function_definition
  name: (scoped_identifier
    name: (identifier) @function.definition))

(call_expression
  function: (identifier) @function)

(call_expression
  function: (scoped_identifier
    name: (identifier) @function))

(call_expression
  function: (field_expression
    field: (field_identifier) @function.method))

(infix_call
  function: (identifier) @function)

(infix_call
  function: (scoped_identifier
    name: (identifier) @function))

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

(boolean_literal) @boolean

(comment) @comment

; Keywords

[
  "fun"
  "struct"
  "var"
  "val"
  "import"
  "as"
  "sizeof"
  "and"
  "or"
] @keyword

[
  "if"
  "else"
  "for"
  "in"
  "while"
  "break"
  "continue"
  "return"
  "defer"
] @keyword.control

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
