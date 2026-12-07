---
title: Standard library
description: Overview of the modules in Blom's standard library.
---

The standard library is a small set of ordinary Blom modules in the [`std/`](https://github.com/xhyrom/blom/tree/main/std) directory of the repository. Most of it is a thin, checked layer over the C standard library. Import a module with the `std/` prefix and call its functions with the module name:

```blom
import std/io;
import std/math;

fun @public main() {
    io::println(math::gcd(12, 18)); // 6
}
```

| Module | Contents |
| --- | --- |
| [`std/prelude`](/reference/std/option-result/) | `Option`, `Result` and their constructors, imported into every module |
| [`std/collections`](/reference/std/collections/) | growable lists, hash maps and sets, double-ended queues |
| [`std/hash`](/reference/std/collections/#hashing-your-own-keys) | hashing primitives, strings and user-defined keys |
| [`std/io`](/reference/std/io/) | printing values, `printf`, reading numbers and lines from standard input |
| [`std/string`](/reference/std/string/) | string methods (`starts_with`, `find`, `trim`, `parse_i64`, ...), character classes, `cstr` conversion, `string::Builder` |
| [`std/math`](/reference/std/math/) | `abs`, `min`, `max`, `clamp` (also as methods), integer powers, number theory, type limits, and C's `libm` |
| [`std/mem`](/reference/std/mem/) | heap allocation that never returns null, copying and comparing memory |
| [`std/random`](/reference/std/random/) | a seedable pseudo-random number generator |
| [`std/time`](/reference/std/time/) | monotonic clocks, wall-clock time and sleeping |
| [`std/process`](/reference/std/process/) | exiting, environment variables |

The compiler looks for the standard library in `$BLOM_STD`, the `-std` flag, next to the `blom` binary, or in a `std` directory above the current directory; `blom std` prints the one it uses. See [Getting started](/guides/getting-started/#finding-the-standard-library).

Each module starts with a comment showing typical use, and every function has a comment above it, so the [source](https://github.com/xhyrom/blom/tree/main/std) is a good second reference.
