# Lexer

**Lexer** turns Blom source text into tokens. It is the first compiler stage; the parser consumes its output.

- `consumers/` scans specific constructs such as numbers, strings and identifiers.
- `reader/` reads the input character by character.
- `tests/` contains the lexer tests.

Unrecognised input becomes an `Illegal` token; the parser reports the diagnostic.
