---
title: Getting started
description: Install the prerequisites, build the blom compiler and run your first program.
---

Blom compiles your program to [QBE](https://c9x.me/compile/) intermediate language, lets `qbe` turn that into assembly, and then uses your system's C compiler to assemble and link a native executable. You need three things installed:

| Tool | Why | How to get it |
| --- | --- | --- |
| [Go](https://go.dev/dl/) 1.23 or newer | builds the `blom` compiler | your package manager or go.dev |
| [QBE](https://c9x.me/compile/) | generates assembly from the IL | `apt install qbe`, `pacman -S qbe`, `brew install qbe`, or build it from source |
| a C compiler (`cc`) | assembles and links, provides libc | `gcc` or `clang` |

Building QBE from source takes a few seconds:

```sh
git clone git://c9x.me/qbe.git
cd qbe
make
sudo make install
```

## Build the compiler

Clone the repository and build `blom`:

```sh
git clone https://github.com/xhyrom/blom.git
cd blom
go build -o bin/blom ./toolchain/cmd/blom
```

Put `bin/` on your `PATH`, or call `bin/blom` directly. Check that it works:

```sh
$ blom version
blom 0.1.0-dev
$ blom std
/home/you/blom/std
```

`blom std` prints where the compiler found the [standard library](/reference/std/). See [Finding the standard library](#finding-the-standard-library) if it can't find it.

## Hello, world

Create `hello.blom`:

```blom title="hello.blom"
import std/io;

fun @public main() {
    io::println("Hello, Blom!");
}
```

and run it:

```sh
$ blom run hello.blom
Hello, Blom!
```

A few things to notice:

- `import std/io;` loads the `io` module from the standard library. Its functions are called with the module name as a prefix: `io::println`.
- `main` is the entry point. It has to be marked `@public` so the linker can see it.
- Statements end with a semicolon, and blocks use braces.

## Compiler commands

| Command | What it does |
| --- | --- |
| `blom run file.blom [args...]` | compiles to a temporary executable and runs it; arguments after the file go to the program, and its exit code becomes `blom`'s exit code |
| `blom build file.blom` | compiles to a native executable named after the source file (`hello`), or `-o name` |
| `blom ir file.blom` | prints the generated QBE IL |
| `blom asm file.blom` | prints the generated assembly |
| `blom std` | prints the standard library directory |
| `blom version` | prints the version |

```sh
blom build hello.blom -o hello   # flags may come before or after the file
./hello

blom ir hello.blom -o hello.ssa  # write the IL to a file instead of stdout
blom run examples/game_of_life.blom --animate
```

### Flags

| Flag | Meaning |
| --- | --- |
| `-o <file>` | output file. For `build` it defaults to the source name without `.blom`; for `ir` and `asm` it defaults to standard output |
| `-I <dir>` | adds a directory to the module search path; can be repeated |
| `-std <dir>` | uses this standard library directory |
| `-target <name>` | the QBE target: `amd64_sysv`, `amd64_apple`, `amd64_win`, `arm64`, `arm64_apple` or `rv64`. Defaults to QBE's default for your machine. `amd64_win` requires QBE 1.3 or newer |

For `run`, flags must come before the file name, because everything after it is passed to your program.

`-target` is mostly useful with `blom asm` to look at the code for another architecture. Building an executable for a different target also needs a C compiler that can assemble and link for it.

## Finding the standard library

`blom` looks for the standard library in this order:

1. the directory in the `BLOM_STD` environment variable (or the `-std` flag),
2. next to the `blom` executable: `../std`, `../share/blom/std`, `std` and `../../std` relative to the binary's directory,
3. a `std` directory in the current directory or any of its parents.

When you build `blom` into `bin/` inside the repository, rule 2 finds the repository's `std/` automatically. If you move the binary somewhere else, set `BLOM_STD`:

```sh
export BLOM_STD=$HOME/blom/std
```

The `QBE` and `CC` environment variables select the `qbe` and C compiler executables, for example `CC=clang blom run hello.blom`.

## When something is wrong

Compiler errors point at the exact spot in your source and often come with a hint. For this program:

```blom fails
fun @public main() {
    val a: i64 = 5;
    val b: i32 = a;
}
```

`blom run` refuses to narrow an `i64` into an `i32` without an explicit cast:

```text
[narrow.blom:3:18] Error: Variable 'b' is declared as 'i32', but assigned a value of type 'i64'
━━━━━━━━━━━━━━━━ code ━━━━━━━━━━━━━━━━
1 | fun @public main() {
2 |     val a: i64 = 5;
3 |     val b: i32 = a;
  |                  ^
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
```

The fix here would be `val b = a as i32;`.

## Next steps

- Take the [language tour](/language/basics/), starting with the basics.
- Browse the [examples](/guides/examples/).
- Look up functions in the [standard library reference](/reference/std/).

## Editor support

The repository has a [tree-sitter grammar](https://github.com/xhyrom/blom/tree/main/tree-sitter-blom) and a [Zed](https://zed.dev) extension in [`editors/zed`](https://github.com/xhyrom/blom/tree/main/editors/zed).
