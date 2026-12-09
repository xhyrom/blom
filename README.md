<div align="right">
  <img src=".github/logo.png" alt="Blom" width="160">
</div>

# Blom

**Blom** is a small, statically typed programming language that compiles to native code through [QBE](https://c9x.me/compile/). Its compiler is written in Go.

```blom
import std/io::{println};

fun fib(n: i64) -> i64 {
    if n < 2 {
        return n;
    }
    return fib(n - 1) + fib(n - 2);
}

fun @public main() {
    for i in 0..10 {
        println("fib({i}) = {fib(i)}");
    }
}
```

Blom has structs and methods, generics, interfaces, enums with pattern matching, slices, string interpolation and a small standard library. There is no garbage collector.

The [documentation](www/) is the complete language and standard-library reference. More complete programs are in [`examples/`](examples).

## Getting started

You need [Go](https://go.dev), [QBE](https://c9x.me/compile/) 1.3 or newer and a C compiler.

```sh
go build -o bin/blom ./toolchain/cmd/blom

bin/blom run hello.blom            # compile and run
bin/blom build hello.blom -o hello # compile to an executable
bin/blom ir hello.blom             # show the generated QBE IL
```

The compiler finds [`std/`](std) automatically next to the binary or in a parent directory. Set `BLOM_STD` to use a different standard library.

See [Getting started](www/src/content/docs/guides/getting-started.md) for installation details and editor support.

## Repository

- [`toolchain/`](toolchain) — the compiler and development tools
- [`qbe/`](qbe) — Go packages for modelling QBE IL and generating assembly through QBE
- [`std/`](std) — the standard library
- [`tree-sitter-blom/`](tree-sitter-blom), [`editors/`](editors) — syntax highlighting and editor support
- [`www/`](www) — the documentation website

Development tasks use [moon](https://moonrepo.dev), for example `moon run toolchain:test` and `moon run www:build`.
