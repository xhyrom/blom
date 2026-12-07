---
title: Command-line tools
description: The blom compiler, the blomray, blomsight and blomprism dev tools, and the blomctl helper.
---

## blom

`blom` is the compiler. Build it from the repository with `go build -o bin/blom ./toolchain/cmd/blom` (see [Getting started](/guides/getting-started/)).

```text
blom run   [flags] <file.blom> [args...]   compile and run a program
blom build [flags] <file.blom>             compile to a native executable
blom ir    [flags] <file.blom>             print the generated QBE IL
blom asm   [flags] <file.blom>             print the generated assembly
blom std                                   print the standard library path
blom version                               print the version
blom help                                  print the usage
```

### Commands

**`blom run`** compiles the program into a temporary directory, runs it with the remaining arguments, standard input and output connected, and deletes it afterwards. `blom run` exits with the program's exit code; if the program is killed by a signal, it reports that and exits with `128 + signal`, like a shell. Flags for `blom` itself must come before the file name.

**`blom build`** writes a native executable. Without `-o` it's named after the source file without `.blom`, in the current directory: `blom build src/game.blom` produces `./game`. For `build`, `ir` and `asm`, flags may also follow the file name: `blom build game.blom -o game`.

**`blom ir`** prints the [QBE intermediate language](https://c9x.me/compile/doc/il.html) the compiler generates, and **`blom asm`** the assembly QBE makes from it. Both write to standard output unless `-o` is given. They're the best way to see how a construct is compiled.

**`blom std`** prints the standard library directory the compiler would use, or an error if there is none.

### Flags

| Flag | Meaning |
| --- | --- |
| `-o <file>` | output file. `build`: defaults to the source name; `ir`/`asm`: defaults to standard output |
| `-I <dir>` | add a directory to the module search path. Can be repeated; directories are searched in order, after the importing file's own directory |
| `-std <dir>` | standard library directory (default: `$BLOM_STD` or auto-detected) |
| `-target <name>` | QBE target: `amd64_sysv`, `amd64_apple`, `amd64_win`, `arm64`, `arm64_apple`, `rv64`. Default: QBE's native target; `amd64_win` requires QBE 1.3 or newer |

### Environment

| Variable | Meaning |
| --- | --- |
| `BLOM_STD` | standard library directory |
| `QBE` | the `qbe` executable to use (default `qbe`) |
| `CC` | the C compiler used to assemble and link (default `cc`). Programs are linked with `-lm` |

### How a program is built

1. The source file and everything it imports are parsed and type-checked.
2. The compiler generates QBE IL (`blom ir`).
3. `qbe` turns the IL into assembly for the target (`blom asm`).
4. `cc` assembles it and links it against the C library and `libm`.

Errors from steps 1–2 are reported with the file, line and column, the source around them, and often a hint. Errors from `qbe` or `cc` are reported as `blom build: ...`.

## Developer tools

The repository has three small tools for working on the compiler. Run them from the repository with `go run ./toolchain/cmd/<tool>`, or build them all with `moon run toolchain:build` into `toolchain/bin/`. Each one accepts `-help` and `-version`.

### blomray

Prints the tokens the lexer produces for a file.

```text
blomray [options] [file.blom...]

  -compact     one line for all tokens
  -pretty      one token per line, aligned and colored
  -no-color    disable colors
  -stdin       read the source from standard input
```

```sh
$ echo 'val x = 5;' | go run ./toolchain/cmd/blomray -stdin -pretty
[0] val        @ row=1 col=1  = val
[1] Identifier @ row=1 col=5  = x
[2] =          @ row=1 col=7
[3] IntLiteral @ row=1 col=9  = 5
[4] ;          @ row=1 col=10
```

### blomsight

Prints the syntax tree the parser builds for a file.

```text
blomsight [options] [file.blom...]

  -compact     a more compact dump
  -analyze     run semantic analysis (type checking) first
  -no-color    disable colors
  -stdin       read the source from standard input
```

```sh
go run ./toolchain/cmd/blomsight -compact examples/hello.blom
```

### blomprism

Turns mangled symbol names, as seen in `blom ir`, `blom asm`, debuggers and profilers, back into readable signatures. Names that aren't mangled are printed unchanged. Without arguments it reads one symbol per line from standard input, so it works as a filter.

```text
blomprism [options] [symbols...]

  -no-params    don't show the parameters
  -no-types     don't show parameter and return types
  -compact      only the function name
  -show-errors  report symbols that can't be demangled
```

```sh
$ go run ./toolchain/cmd/blomprism _Z3addii_Ri
add(i32, i32) -> i32
$ go run ./toolchain/cmd/blomprism -compact _Z3addii_Ri
add
```

## For contributors

### moon tasks

The repository uses [moon](https://moonrepo.dev) to run tasks:

| Task | What it does |
| --- | --- |
| `moon run toolchain:build` | builds `blom`, `blomray`, `blomsight` and `blomprism` into `toolchain/bin/` |
| `moon run toolchain:test` | runs the unit tests and the end-to-end tests (these need `qbe` and `cc`) |
| `moon run toolchain:lint` | checks `gofmt` formatting and runs `go vet` |
| `moon run www:dev` | starts this website locally |
| `moon run www:build` | builds this website |

A `blom` built into `toolchain/bin/` finds the repository's `std/` on its own.

The end-to-end tests (`toolchain/tests/e2e_test.go`) compile and run every program in `toolchain/tests/testdata/` and `examples/`. The output of `name.blom` is compared with `name.out` (for the examples, with `toolchain/tests/examples/name.out`). Comment lines in the program set the arguments (`// args: one two`), standard input (`// stdin: 3\n4`), the expected exit code (`// expect-exit: 3`), or a compiler error the program must produce (`// expect-error: Unknown function 'nope'`). `go test ./tests -update`, run in `toolchain/`, rewrites the `.out` files from the actual output.

### blomctl

`./blomctl` is a small shell wrapper around moon and the tools, run from the repository root (it needs moon installed):

| Command | Runs |
| --- | --- |
| `./blomctl build` | `moon run :build` |
| `./blomctl test` | `moon run :test` |
| `./blomctl run <file> [args...]` | `go run ./toolchain/cmd/blom run <file> [args...]` |
| `./blomctl compile <file> [-o out]` | `blom build`, writing to `build/<name>` by default |
| `./blomctl ir <file>` | `blom ir <file>` |
| `./blomctl ray <file>` | `blomray <file>` |
| `./blomctl sight <file>` | `blomsight <file>` |
| `./blomctl prism <symbol>` | `blomprism <symbol>` |
| `./blomctl moon <task>` | `moon run <task>` |
| `./blomctl clean` | empties `build/` |

`--no-colors` turns off colored output, `-h` shows the help.
