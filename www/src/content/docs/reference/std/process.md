---
title: std/process
description: Exiting the program and reading environment variables.
---

```blom nocheck
import std/process;
```

The running process. Command-line arguments aren't here: they're the [`args` parameter of `main`](/language/basics/#the-entry-point).

## Example

```blom new
import std/io;
import std/process;

fun @public main(args: []string) {
    if args.len() < 2 {
        io::println("usage: greet <name>");
        process::exit(2);
    }

    val name = args[1];
    val user = process::env("USER");
    if process::has_env("USER") {
        io::println("hello {name}, from {user}");
    } else {
        io::println("hello {name}");
    }
}
```

## Functions

| Signature | Description |
| --- | --- |
| `fun exit(code: i32)` | ends the program immediately with an exit code (C's `exit`); buffered output is flushed |
| `fun abort()` | ends the program abnormally (C's `abort`), without flushing output |
| `fun env(name: string) -> string` | the value of an environment variable, or `""` when it isn't set |
| `fun has_env(name: string) -> bool` | whether an environment variable is set, even to an empty value |

Returning a value from `main` is the usual way to set the exit code; `exit` is for leaving from deep inside the program.
