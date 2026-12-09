---
title: Modules and visibility
description: Splitting a program into files, imports, aliases, @public and the standard library.
---

Every `.blom` file is a module. A module can use the functions and structs of another module after importing it, but only the ones marked `@public`.

## A two-file program

```blom nocheck title="geometry/shapes.blom"
struct @public Rect {
    width: f64,
    height: f64,
}

fun @public Rect::area(self: Rect) -> f64 {
    return self.width * self.height;
}

fun @public square(side: f64) -> Rect {
    return Rect { width: side, height: side };
}

// not @public: only usable inside this file
fun helper() -> i32 {
    return 1;
}
```

```blom nocheck title="main.blom"
import std/io;
import geometry/shapes;

fun @public main() {
    val r = shapes::Rect { width: 2.0, height: 3.0 };
    io::println(r.area());                 // 6

    val s: shapes::Rect = shapes::square(4.0);
    io::println(s.area());                 // 16
}
```

```sh
$ blom run main.blom
6
16
```

## Imports

`import path/to/module;` loads `path/to/module.blom`. Paths use `/`, have no `.blom` extension, and can't contain `..`. The last segment becomes the module's name, which you use as a prefix: after `import geometry/shapes;` you write `shapes::square(4.0)` and `shapes::Rect`.

Imports usually go at the top of the file. A module is compiled once however many files import it, and two modules may import each other.

Imports are not transitive by default: if `main.blom` imports `shapes`, and `shapes` imports `std/io`, `main.blom` still has to import `std/io` itself to call `io::println`. A module can deliberately re-export names with `import @public`, described below.

### Importing names directly

A whole-module import requires its prefix. Import selected names with braces to use them directly, with `as` for a local alias:

```blom nocheck
import std/io::{println, print};
import std/math::{max as maximum};
import std/collections::{List, Map, Entry};

fun @public main() {
    println(maximum(2, 7)); // 7

    var numbers = List<i32>::new();
    numbers.push(4);
}
```

A brace followed by `*` imports all public names, still without a module prefix:

```blom nocheck
import std/io::*;
import std/collections::*;
```

These forms are equivalent:

```blom nocheck
import std/io;
import std/io::println;

io::println("with a module prefix");
println("imported directly");
```

Local declarations take precedence over imported glob names. Import names explicitly when you want a call to be unambiguous to the reader.

### Module aliases

`as` also gives an imported module a different name. You need one when two imports would end in the same name:

```blom nocheck
import client/util;
import server/util as server_util;

fun @public main() {
    util::connect();
    server_util::listen();
}
```

Without the alias, the compiler stops with "Module name 'util' is already used by another import".

## Where modules are found

Paths starting with `std/` always come from the [standard library](/reference/std/) directory. Any other import is looked up:

1. relative to the directory of the file that contains the `import`,
2. then in each directory given with `-I` on the command line, in order.

```sh
blom run -I vendor -I lib main.blom
```

A missing module is reported as "Cannot find module 'does/not/exist'".

## Visibility

Functions, structs, enums and interfaces are private to their module by default. Mark them with `@public` to export them:

```blom nocheck
struct @public Point {   // the type can be named outside
    x: i32,
    y: i32,
}

fun @public Point::origin() -> Point {   // callable outside
    return Point {};
}

fun clamp_coordinate(n: i32) -> i32 {    // private
    return n;
}
```

Using a private function or struct from another module is an error:

```text
Error: Function 'helper' is private to module 'counter'
Error: Type 'Secret' is private to module 'hidden'
```

A struct's fields are always accessible once the struct is public; there's no per-field visibility. Methods need their own `@public`.

Private names don't clash across modules: two modules can each have their own private `helper`.

`main` is the one function that must be `@public` even though nobody imports it: it's the program's entry point and the linker has to find it.

## Re-exporting names

Mark a selected-name or glob import `@public` to expose its names again to modules that import this file. A plain whole-module import (`import @public path/to/module;`) is rejected: name the items or use `::*`. This is how a facade module gives users one convenient entry point:

```blom nocheck title="std/collections.blom"
import @public std/collections/list::{List, ListIterator};
import @public std/collections/map::{Map, Entry, MapIterator};
import @public std/collections/set::Set;
import @public std/collections/deque::Deque;
```

A client can then write `import std/collections::{List, Map};` without knowing the individual implementation files. Re-export only the intended public surface; ordinary imports remain private.

## The prelude

Every module implicitly imports [`std/prelude`](/reference/std/option-result/), so `Option`, `Result`, `Some`, `None`, `Ok` and `Err` need no import. The prelude is itself made of public re-exports. Your own declarations take precedence if they use one of those names.

## Namespaces

Paths with `::` name things inside modules and types:

| Path | Meaning |
| --- | --- |
| `io::println(x)` | function `println` in module `io` |
| `shapes::Rect` | struct `Rect` in module `shapes` |
| `shapes::Rect { width: 1.0 }` | a struct literal of that type |
| `random::Random::new(42)` | static function `new` of struct `Random` in module `random` |
| `math::i64::max()` | static function `max` on the type `i64`, declared in module `math` |
| `Vec2::new(1.0, 2.0)` | static function of a struct in the current module |

Methods declared in another module are called with a dot as usual (`r.area()`, `x.abs()`) as long as that module is imported.

## The standard library

The standard library is a directory of ordinary Blom modules, imported with the `std/` prefix: `import std/io;`, `import std/string;`. The compiler finds it through `BLOM_STD`, `-std` or next to the `blom` binary; see [Getting started](/guides/getting-started/#finding-the-standard-library). The [standard library reference](/reference/std/) lists every module.
