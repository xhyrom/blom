# Debug

**Debug** creates compiler diagnostics: errors, warnings and hints with the relevant source line, row and column. The lexer, parser, analyzer and compiler use it to explain problems to the user.

`ThrowError` prints the diagnostic and exits with status 1; compiler diagnostics deliberately stop compilation rather than being returned as ordinary Go errors.
