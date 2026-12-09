<div id="toc"><img src=".github/logo.png" alt="Blom" width="213" height="191" align="right">
  <ul style="list-style: none">
    <summary>
      <h1>Blom</h1>
    </summary>
  </ul>
</div>

**Blom** is a small, statically typed programming language that compiles to native code through [QBE](https://c9x.me/compile/). The compiler is written in Go.

```blom
import std/io;

struct Vec2 {
    x: f64,
    y: f64,
}

fun Vec2::scale(self: Vec2*, factor: f64) {
    self.x *= factor;
    self.y *= factor;
}

fun fib(n: i64) -> i64 {
    if n < 2 {
        return n;
    }

    return fib(n - 1) + fib(n - 2);
}

fun @public main() {
    for i in 0..10 {
        io::println("fib({i}) = {fib(i)}");
    }

    var v = Vec2 { x: 1.5, y: -2.0 };
    v.scale(2.0);
    io::println("v = ({v.x}, {v.y})");

    val primes = [2, 3, 5, 7, 11];
    for i, p in primes[1..] {
        io::println("#{i}: {p}");
    }
}
```

More in [`examples/`](examples): FizzBuzz, an ASCII Mandelbrot, Conway's Game of Life (`blom run examples/game_of_life.blom --animate`), a prime sieve, bouncing particles, word statistics, word frequencies with a hash map and a maze solved by breadth-first search.

## If and block expressions

A block's final expression without a semicolon is its value. This works for standalone blocks and for `if` branches:

```blom
fun adjusted_absolute(n: i64) -> i64 {
    val absolute = if n < 0 {
        -n
    } else {
        n
    };

    val adjusted = {
        val bias = 1;
        absolute + bias
    };

    return adjusted;
}
```

A final `value` produces a result, while `value;` is an expression statement whose result is discarded, leaving a normally completing block `void`. Empty blocks and blocks without a tail are also `void`. Value-producing `if` expressions require an `else`, and their normally completing branches must share a compatible type, using the same conversions as `match`. Statement `if` without `else` remains valid. Within a function body, an ordinary final expression still requires `;`: a final `foo()` without one is an error, not an implicit return; use `return` as above. Statement-position `if`, `match`, and standalone blocks evaluate and discard their value. A block used as a `match` arm can likewise produce a value through its final no-semicolon expression.

## Deferred cleanup

```blom
fun example() {
    defer io::println("function cleanup");

    {
        defer resource.close();
        defer {
            io::println("block cleanup");
        }
    }
}
```

`defer` registers a call or block to run when execution leaves the current lexical block. Deferred actions run in LIFO order, with inner blocks cleaned up before outer blocks. A loop body is a new block for every iteration, so its deferred actions run at the end of each iteration. Cleanup also runs before `return`, `break` and `continue` transfer control.

Deferred calls and their arguments, like deferred block bodies, are evaluated only when the cleanup runs, so they observe the variables' current values. A returned value is evaluated and saved before cleanup runs. Immediate process termination, such as `process::exit`, `abort` or a bounds-check failure, does not run deferred actions.

## Standard library

| Module | What |
| --- | --- |
| `std/io` | `print`/`println` for strings and every primitive, `printf`, reading numbers and lines |
| `std/math` | `abs`, `min`, `max`, `clamp` (also as methods: `x.abs()`), `ipow`, `gcd`, `lcm`, `is_prime`, `fact`, limits like `i64::max()`, and libm (`sqrt`, `pow`, `sin`, ...) |
| `std/mem` | checked `alloc`, `zeroed`, `resize`, `free`, `copy`, `set`, `equal` |
| `std/string` | methods on `string` (`find`, `contains`, `starts_with`, `trim`, `split`, `parse_i64`, ...), C string conversions and a growable `string::Builder` |
| `std/random` | a seedable xorshift `random::Random` with `range`, `float` and `chance` |
| `std/time` | monotonic `now_ns`/`now_ms`, `unix`, `sleep_ms` |
| `std/process` | `exit`, `env` |
| `std/collections` | `List<T>`: a growable array with `push`, `pop`, `insert`, `remove`, `contains`, `sort`, `reverse` and slicing |
| | `Map<K, V>`: a hash map with `insert`, `get`, `get_or`, `entry`, `remove` and iteration over entries |
| | `Set<T>`: a hash set with `union`, `intersection` and `difference` |
| | `Deque<T>`: a ring buffer with `push_front`/`push_back` and `pop_front`/`pop_back` |
| `std/hash` | `hash()` for every primitive and string, and `hash::combine` for your own keys |

Imports can bring names in directly: `import std/collections::{Map, Entry};`, `import std/io::*;`, `import std/math::{max as maximum};`. Generics are monomorphized (`struct List<T>`, `fun max<T>(a: T, b: T) -> T`, with inference) and can be constrained by Kotlin-style interfaces: `interface Shape { fun area() -> f64; }`, `struct Circle : Shape`, `fun total<T : Shape>(shapes: []T)`. An interface is also a type: `val shape: Shape = &circle;` holds a pointer to a struct implementing it and dispatches calls through a vtable (`List<Shape>` works too). Primitives and strings implement the built-in `Equatable<T>`, `Comparable<T>` and `Hashable`; on structs `==` and `<` call the `equals` and `compare` methods, and anything with `iter()`/`next()` works in `for ... in`.

Enums carry data (`enum Shape { Circle(f64), Rect(f64, f64), Empty }`) and are taken apart with `match`, which checks that every case is handled and can be used as an expression: `match shape { Circle(r) => 3.14 * r * r, Rect(w, h) if w == h => w * w, _ => 0.0 }`. Patterns can be nested, combined with `|` and guarded with `if`; `match` also works on numbers, chars, strings and bools. `Option<T>` (`Some`/`None`) and `Result<T, E>` (`Ok`/`Err`) are in the prelude, so they need no import.

Strings are `{pointer, length}` views with `s.len()`, `s[i]`, `s[a..b]` and `==` built in; `"x = {x:.2}"` interpolates. Arrays (`[4]i32`) and slices (`[]i32`) are bounds checked. C strings are a separate `cstr` type.

## Getting started

You need [Go](https://go.dev), [QBE](https://c9x.me/compile/) 1.3 or newer and a C compiler (`cc`) for assembling and linking. (QBE 1.2 works too, but limits names to 80 characters, so long generic symbols get shortened.)

```sh
go build -o bin/blom ./toolchain/cmd/blom

bin/blom run hello.blom            # compile and run
bin/blom build hello.blom -o hello # compile to an executable
bin/blom ir hello.blom             # show the generated QBE IL
```

The standard library in [`std/`](std) is found automatically next to the `blom` binary or in a parent directory of the working directory; point `BLOM_STD` at it otherwise.

## Repository

| Path | What |
| --- | --- |
| [`toolchain/`](toolchain) | the compiler (`blom`) and dev tools: `blomray` (tokens), `blomsight` (AST), `blomprism` (symbol demangler) |
| [`qbe/`](qbe) | Go library modelling the QBE intermediate language |
| [`std/`](std) | the standard library |
| [`tree-sitter-blom/`](tree-sitter-blom), [`editors/`](editors) | syntax highlighting |
| [`www/`](www) | the documentation website |

Development tasks run through [moon](https://moonrepo.dev) (`moon run toolchain:test`) or the `./blomctl` helper.
