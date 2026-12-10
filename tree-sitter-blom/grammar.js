/**
 * @file Tree-sitter grammar for Blom, a small statically typed language that compiles to native code through QBE
 * @author Jozef Steinhübl <contact@xhyrom.dev>
 * @license EUPL-1.2
 */

/// <reference types="tree-sitter-cli/dsl" />
// @ts-check

// Operator precedence, from the loosest to the tightest binding. It mirrors
// `toolchain/tokens/tokens.go` (plus infix calls, which sit between shifts
// and comparisons).
const PREC = {
  assign: 1,
  or: 2,
  and: 3,
  bitwise_or: 4,
  bitwise_xor: 5,
  bitwise_and: 6,
  equality: 7,
  relational: 8,
  infix: 9,
  shift: 10,
  additive: 11,
  multiplicative: 12,
  cast: 13,
  unary: 14,
  member: 15,
  call: 16,
};

const PRIMITIVE_TYPES = [
  "i8",
  "u8",
  "i16",
  "u16",
  "i32",
  "u32",
  "i64",
  "u64",
  "f32",
  "f64",
  "bool",
  "char",
  "string",
  "cstr",
  "void",
];

const DECIMAL = /[0-9][0-9_]*/;
const EXPONENT = /[eE][+-]?[0-9][0-9_]*/;

module.exports = grammar({
  name: "blom",

  word: ($) => $.identifier,

  extras: ($) => [/\s/, $.comment],

  supertypes: ($) => [$._declaration, $._statement, $._expression, $._type],

  conflicts: ($) => [
    // `if ready {` — the compiler never reads a struct literal in the
    // condition of an if/while/for, the `{` opens the body. Tree-sitter can't
    // carry that context, so both readings are explored (GLR): the struct
    // literal one dies as soon as the braces hold statements instead of
    // `field: value` pairs, and `struct_expression` has a negative dynamic
    // precedence for the rare case where both readings survive (`if x {}`).
    [$._expression, $.struct_expression],
    // `x as T * y` — the compiler reads `*` after a type as a pointer only
    // when no operand follows it. Both readings are explored here: the
    // pointer one dies when an operand follows (`x as i64 * 2`), the
    // multiplication one when nothing does (`p as Node*)`). When both are
    // valid (`x as T * -y`, `x as T * &y`) the negative dynamic precedence
    // of `pointer_type` prefers the multiplication, like the compiler does
    // for `-`; for `&`/`*` operands the compiler picks the pointer instead,
    // an approximation accepted here.
    [$.cast_expression, $.pointer_type],
    // Structural nodes can end a block as a value or precede another
    // statement. Explore both; their dynamic precedence below distinguishes
    // an actual final value from a statement with an expression continuation.
    [$._statement, $._expression],
  ],

  rules: {
    source_file: ($) => repeat($._declaration),

    _declaration: ($) =>
      choice($.import_declaration, $.function_definition, $.struct_definition),

    comment: (_) => token(seq("//", /.*/)),

    // Declarations

    import_declaration: ($) =>
      seq(
        "import",
        field("path", $.import_path),
        optional(seq("as", field("alias", $.identifier))),
        ";",
      ),

    // A slash separated module path: `std/io`, `modules/geo/shapes`.
    import_path: ($) =>
      seq($.identifier, repeat(seq(choice("/", "."), $.identifier))),

    annotation: ($) => seq("@", field("name", $.identifier)),

    function_definition: ($) =>
      seq(
        "fun",
        repeat(field("annotation", $.annotation)),
        field("name", choice($.identifier, $.scoped_identifier)),
        field("parameters", $.parameter_list),
        optional(seq("->", field("return_type", $._type))),
        // native (`@native`) functions have no body
        choice(field("body", $.block), ";"),
      ),

    parameter_list: ($) =>
      seq(
        "(",
        optional(commaSep1(choice($.parameter, $.variadic_parameter))),
        optional(","),
        ")",
      ),

    parameter: ($) =>
      seq(
        field("name", $.identifier),
        ":",
        field("type", $._type),
        optional(seq("=", field("default", $._expression))),
      ),

    variadic_parameter: (_) => "...",

    struct_definition: ($) =>
      seq(
        "struct",
        repeat(field("annotation", $.annotation)),
        field("name", alias($.identifier, $.type_identifier)),
        field("body", $.field_declaration_list),
      ),

    field_declaration_list: ($) =>
      seq("{", optional(commaSep1($.field_declaration)), optional(","), "}"),

    field_declaration: ($) =>
      seq(
        field("name", alias($.identifier, $.field_identifier)),
        ":",
        field("type", $._type),
      ),

    // Statements

    _statement: ($) =>
      choice(
        $.variable_declaration,
        prec.dynamic(1, $.if_statement),
        $.while_statement,
        $.for_statement,
        $.for_in_statement,
        $.break_statement,
        $.continue_statement,
        $.return_statement,
        $.defer_statement,
        prec.dynamic(1, $.block),
        $.expression_statement,
      ),

    block: ($) =>
      seq(
        "{",
        repeat($._statement),
        optional(prec.dynamic(2, field("value", $._expression))),
        "}",
      ),

    // `var` is mutable, `val` immutable; the type is optional with an
    // initializer, the initializer optional with a type.
    variable_declaration: ($) =>
      seq(
        choice("var", "val"),
        field("name", $.identifier),
        optional(seq(":", field("type", $._type))),
        optional(seq("=", field("value", $._expression))),
        ";",
      ),

    if_statement: ($) =>
      seq(
        "if",
        field("condition", $._expression),
        field("consequence", $.block),
        optional(
          seq("else", field("alternative", choice($.block, $.if_statement))),
        ),
      ),

    while_statement: ($) =>
      seq("while", field("condition", $._expression), field("body", $.block)),

    // for var i = 0; i < 10; i += 1 { }
    // for i < 10; i += 1 { }
    for_statement: ($) =>
      seq(
        "for",
        optional(field("initializer", $.variable_declaration)),
        field("condition", $._expression),
        ";",
        field("update", $._expression),
        field("body", $.block),
      ),

    // for i in 0..10 { }
    // for c in text { }
    // for i, x in xs { }
    for_in_statement: ($) =>
      seq(
        "for",
        optional(seq(field("index", $.identifier), ",")),
        field("value", $.identifier),
        "in",
        field("iterable", choice($._expression, $.range_expression)),
        field("body", $.block),
      ),

    // A half-open range, only valid as the iterable of a for-in loop.
    range_expression: ($) =>
      seq(field("start", $._expression), "..", field("end", $._expression)),

    break_statement: (_) => seq("break", ";"),

    continue_statement: (_) => seq("continue", ";"),

    return_statement: ($) => seq("return", optional($._expression), ";"),

    defer_statement: ($) =>
      seq(
        "defer",
        choice(
          seq(field("body", choice($.call_expression, $.infix_call)), ";"),
          // `defer { … }` ends at its block, like the compiler reads it: a
          // following `(` starts the next statement, not a call on the block.
          prec(PREC.call + 1, field("body", $.block)),
        ),
      ),

    expression_statement: ($) => seq($._expression, ";"),

    // Expressions

    _expression: ($) =>
      choice(
        $.assignment_expression,
        $.compound_assignment_expression,
        $.if_statement,
        $.block,
        $.binary_expression,
        $.infix_call,
        $.cast_expression,
        $.unary_expression,
        $.call_expression,
        $.index_expression,
        $.slice_expression,
        $.field_expression,
        $.struct_expression,
        $.array_expression,
        $.sizeof_expression,
        $.parenthesized_expression,
        $.scoped_identifier,
        $.identifier,
        $.integer_literal,
        $.float_literal,
        $.char_literal,
        $.string_literal,
        $.boolean_literal,
      ),

    assignment_expression: ($) =>
      prec.right(
        PREC.assign,
        seq(
          field("left", $._expression),
          field("operator", "="),
          field("right", $._expression),
        ),
      ),

    compound_assignment_expression: ($) =>
      prec.right(
        PREC.assign,
        seq(
          field("left", $._expression),
          field(
            "operator",
            choice("+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=", "<<=", ">>="),
          ),
          field("right", $._expression),
        ),
      ),

    binary_expression: ($) => {
      /** @type {[number, RuleOrLiteral][]} */
      const table = [
        [PREC.or, choice("||", "or")],
        [PREC.and, choice("&&", "and")],
        [PREC.bitwise_or, "|"],
        [PREC.bitwise_xor, "^"],
        [PREC.bitwise_and, "&"],
        [PREC.equality, choice("==", "!=")],
        [PREC.relational, choice("<", "<=", ">", ">=")],
        [PREC.shift, choice("<<", ">>")],
        [PREC.additive, choice("+", "-")],
        [PREC.multiplicative, choice("*", "/", "%")],
      ];

      return choice(
        ...table.map(([precedence, operator]) =>
          prec.left(
            precedence,
            seq(
              field("left", $._expression),
              field("operator", operator),
              field("right", $._expression),
            ),
          ),
        ),
      );
    },

    // A call of an `@infix` function between its two arguments: `3 max 9`,
    // `10 ops::minus 4`.
    infix_call: ($) =>
      prec.left(
        PREC.infix,
        seq(
          field("left", $._expression),
          field("function", choice($.identifier, $.scoped_identifier)),
          field("right", $._expression),
        ),
      ),

    cast_expression: ($) =>
      prec(
        PREC.cast,
        seq(field("value", $._expression), "as", field("type", $._type)),
      ),

    unary_expression: ($) =>
      prec(
        PREC.unary,
        seq(
          field("operator", choice("-", "+", "~", "!", "&", "*")),
          field("operand", $._expression),
        ),
      ),

    // Calls of functions (`f(x)`), module functions and static methods
    // (`io::println(x)`, `Vec2::new(1.0, 2.0)`) and methods (`v.length()`,
    // where `function` is a `field_expression`).
    call_expression: ($) =>
      prec(
        PREC.call,
        seq(
          field("function", $._expression),
          field("arguments", $.argument_list),
        ),
      ),

    argument_list: ($) =>
      seq(
        "(",
        optional(commaSep1(choice($._expression, $.named_argument))),
        optional(","),
        ")",
      ),

    named_argument: ($) =>
      seq(field("name", $.identifier), ":", field("value", $._expression)),

    // a[i]
    index_expression: ($) =>
      prec(
        PREC.call,
        seq(
          field("value", $._expression),
          "[",
          field("index", $._expression),
          "]",
        ),
      ),

    // s[a..b], s[a..], s[..b], s[..]
    slice_expression: ($) =>
      prec(
        PREC.call,
        seq(
          field("value", $._expression),
          "[",
          optional(field("start", $._expression)),
          "..",
          optional(field("end", $._expression)),
          "]",
        ),
      ),

    field_expression: ($) =>
      prec.left(
        PREC.member,
        seq(
          field("value", $._expression),
          ".",
          field("field", alias($.identifier, $.field_identifier)),
        ),
      ),

    // A module path: `io::println`, `math::i64::max`, `Vec2::new`.
    scoped_identifier: ($) =>
      prec.left(
        PREC.member,
        seq(
          field(
            "path",
            choice($.identifier, $.primitive_type, $.scoped_identifier),
          ),
          "::",
          field("name", choice($.identifier, $.primitive_type)),
        ),
      ),

    struct_expression: ($) =>
      prec.dynamic(
        -1,
        seq(
          field(
            "name",
            choice(
              alias($.identifier, $.type_identifier),
              $.scoped_type_identifier,
            ),
          ),
          field("body", $.field_initializer_list),
        ),
      ),

    field_initializer_list: ($) =>
      seq("{", optional(commaSep1($.field_initializer)), optional(","), "}"),

    field_initializer: ($) =>
      seq(
        field("name", alias($.identifier, $.field_identifier)),
        ":",
        field("value", $._expression),
      ),

    // [1, 2, 3]
    array_expression: ($) =>
      seq("[", optional(commaSep1($._expression)), optional(","), "]"),

    sizeof_expression: ($) =>
      seq("sizeof", "(", field("type", $._type), ")"),

    parenthesized_expression: ($) => seq("(", $._expression, ")"),

    // Types

    _type: ($) =>
      choice(
        $.primitive_type,
        alias($.identifier, $.type_identifier),
        $.scoped_type_identifier,
        $.pointer_type,
        $.array_type,
        $.slice_type,
      ),

    primitive_type: (_) => choice(...PRIMITIVE_TYPES),

    // A struct from another module: `geo::Vec2`.
    // The module may share a primitive's name: `string::Builder`.
    scoped_type_identifier: ($) =>
      seq(
        field("path", choice($.identifier, $.primitive_type, $.scoped_identifier)),
        "::",
        field("name", alias($.identifier, $.type_identifier)),
      ),

    // Pointers are postfix: `i32*`, `u8**`, `geo::Vec2*`.
    pointer_type: ($) =>
      prec.dynamic(-1, prec(PREC.cast, seq(field("type", $._type), "*"))),

    // A fixed-size array: `[3]i32`. A trailing `*` belongs to the element
    // type (`[3]i32*` is an array of pointers).
    array_type: ($) =>
      prec(
        PREC.cast - 1,
        seq(
          "[",
          field("length", $.integer_literal),
          "]",
          field("element", $._type),
        ),
      ),

    // A slice: `[]u8`.
    slice_type: ($) =>
      prec(PREC.cast - 1, seq("[", "]", field("element", $._type))),

    // Literals

    // 42, 1_000_000, 0xff, 0b1010, 0o17, 1e9 (a whole number with an
    // exponent is an integer)
    integer_literal: (_) =>
      token(
        choice(
          /0[xX][0-9a-fA-F_]*/,
          /0[bB][01_]*/,
          /0[oO][0-7_]*/,
          seq(DECIMAL, optional(EXPONENT)),
        ),
      ),

    // 3.14, 2.5e-3; a digit must follow the dot (`5.abs()` is a method call)
    float_literal: (_) =>
      token(seq(DECIMAL, ".", /[0-9][0-9_]*/, optional(EXPONENT))),

    escape_sequence: (_) =>
      token.immediate(
        seq("\\", choice(/[ntr0abfve\\"']/, /x[0-9a-fA-F]{2}/)),
      ),

    char_literal: ($) =>
      seq(
        "'",
        choice(
          $.escape_sequence,
          alias(token.immediate(/[^'\\]/), $.character),
        ),
        token.immediate("'"),
      ),

    // Strings may span lines and embed `{expression}` or
    // `{expression:spec}`; `{{` and `}}` are literal braces.
    string_literal: ($) =>
      seq(
        '"',
        repeat(
          choice(
            alias(token.immediate(prec(1, /[^"\\{}]+/)), $.string_content),
            $.escape_sequence,
            alias(token.immediate(choice("{{", "}}")), $.escape_sequence),
            $.interpolation,
          ),
        ),
        token.immediate('"'),
      ),

    // The compiler reads an interpolation up to the first `}`, so the
    // expression can't hold braces (struct literals, nested interpolations);
    // the format spec follows a single `:`.
    interpolation: ($) =>
      seq(
        token.immediate("{"),
        field("expression", $._expression),
        optional(seq(":", field("format_spec", $.format_spec))),
        "}",
      ),

    // printf-like: `.2`, `5`, `-8`, `x`, `o`, `e`
    format_spec: (_) => token.immediate(/[^}"\n]+/),

    boolean_literal: (_) => choice("true", "false"),

    identifier: (_) => /[A-Za-z_][A-Za-z0-9_]*/,
  },
});

/**
 * One or more `rule`s separated by commas (no trailing comma).
 *
 * @param {RuleOrLiteral} rule
 * @returns {SeqRule}
 */
function commaSep1(rule) {
  return seq(rule, repeat(seq(",", rule)));
}
