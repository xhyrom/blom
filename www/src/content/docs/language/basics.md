---
title: Basics
description: The shape of a Blom program, comments, identifiers and keywords.
---

A Blom program is one or more `.blom` files. Each file is a [module](/language/modules/) and contains **functions**, **structs**, **enums**, **interfaces** and import declarations. There are no global variables and no top-level executable statements.

```blom title="basics.blom"
// Everything after two slashes is a comment.
import std/io;

struct Point {
    x: i32,
    y: i32,
}

fun manhattan(p: Point) -> i32 {
    return p.x + p.y;
}

fun @public main() {
    val p = Point { x: 3, y: 4 };
    io::println(manhattan(p)); // 7
}
```

## The entry point

Execution starts in `main`. It must be `@public`. It may return an `i32`, which becomes the process exit code; without a return type it returns `0`. To read the command line, give it a parameter of type `[]string`, a [slice](/language/arrays/) of strings:

```blom
import std/io;

fun @public main(args: []string) -> i32 {
    for i, arg in args {
        io::println("argument {i}: {arg}");
    }
    return 0;
}
```

`args[0]` is the program path. The C-style form `main(argc: i32, argv: cstr*)` works too, for code that hands the arguments to C.

## Statements and blocks

Statements end with `;`. Blocks are written with braces and open a new scope; you can also write a bare `{ ... }` block to limit where a variable is visible. Conditions of `if`, `while` and `for` are written without parentheses.

```blom
import std/io;

fun @public main() {
    val answer = 42;
    {
        val answer = 7; // a different variable that shadows the outer one
        io::println(answer);
    }
    io::println(answer);
}
```

## Comments

Only line comments exist: `//` up to the end of the line. There are no block comments. By convention, a comment directly above a function describes it, and a comment block at the top of a file describes the module.

## Identifiers

Names start with a letter or `_` and continue with letters, digits or `_`: `count`, `_tmp`, `Vec2`, `read_i64`. The usual style is `snake_case` for functions and variables and `PascalCase` for structs.

These words are reserved:

```text
fun return val var if else for in while break continue defer
import as struct enum interface match sizeof and or true false
```

Type names such as `i32` or `string` are not reserved, so `val string = "x";` compiles, but it's clearer to avoid reusing them as variable names.

## Annotations

Annotations start with `@` and go right after `fun`, `struct`, `enum`, `interface` or `import`. `@public` on an import re-exports its names:

| Annotation | Meaning |
| --- | --- |
| `@public` | visible from other modules (and, for `main`, to the linker) |
| `@native` | a C function implemented elsewhere; declared without a body |
| `@nomangle` | keep the function's plain name as its symbol |
| `@infix` | a two-parameter function that can be called between its arguments, `a max b` |

They're covered in [Modules](/language/modules/), [Calling C](/language/calling-c/) and [Functions](/language/functions/#infix-functions).
