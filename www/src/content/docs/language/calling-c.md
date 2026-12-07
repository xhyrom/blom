---
title: Calling C
description: Declaring C functions with @native, cstr, variadic functions, struct ABI compatibility and @nomangle.
---

Blom programs are linked by the system C compiler against the C standard library (`libc`) and the math library (`libm`). Any function from those can be called from Blom after declaring it with `@native`. The standard library does exactly this: `io::printf` is C's `printf`, `math::sqrt` is C's `sqrt`.

## Declaring a C function

A native declaration has the C function's name, its parameters and return type in Blom types, and a `;` instead of a body:

```blom
import std/io;

// from the C standard library
struct Division {
    quotient: i32,
    remainder: i32,
}

fun @native div(numerator: i32, denominator: i32) -> Division;
fun @native hypot(x: f64, y: f64) -> f64;
fun @native abs(n: i32) -> i32;

fun @public main() {
    val d = div(17, 5);
    io::println(d.quotient);       // 3
    io::println(d.remainder);      // 2
    io::println(hypot(3.0, 4.0));  // 5
    io::println(abs(-7));          // 7
}
```

The compiler trusts the declaration: if the types don't match the real C function, the program misbehaves. Map the C types like this:

| C | Blom |
| --- | --- |
| `char`, `signed char`, `unsigned char` | `i8`, `u8` (or `char`) |
| `short`, `int`, `long` (64-bit Unix) | `i16`, `i32`, `i64` |
| `unsigned ...`, `size_t` | `u16`, `u32`, `u64` |
| `float`, `double` | `f32`, `f64` |
| `const char*` (a C string) | `cstr` |
| `T*`, `void*` | `T*`, `void*` |
| a `struct` | a Blom struct with the same fields in the same order |

Blom structs have C's memory layout and calling convention, so they can be passed to and returned from C functions by value, like `div_t` above, or by pointer.

A native function can be `@public` like any other. Without `@public`, the declaration is only visible in its own module.

## C strings: `cstr`

C functions take strings as `cstr`: a pointer to bytes that ends with a NUL byte. Blom's own `string` isn't NUL-terminated in general, so the two are different types.

- A string **literal** converts to `cstr` automatically: `puts("hello")` works.
- A `string` **variable** needs `string::to_cstr(text)`, which copies it into a NUL-terminated heap buffer. Free it with `mem::free` when C no longer needs it.
- A `cstr` returned by C becomes a `string` with `string::from_cstr(c)`, which views the same bytes.

```blom
import std/io;
import std/mem;
import std/string;

fun @native puts(text: cstr) -> i32;
fun @native getenv(name: cstr) -> cstr;

fun @public main() {
    puts("a literal is a cstr already");

    val name = "blom";
    val c_name = string::to_cstr(name);
    puts(c_name);
    mem::free(c_name);

    val shell = getenv("SHELL");
    if shell as u64 != 0 {
        val text = string::from_cstr(shell);
        val size = text.len();
        io::println("SHELL is {text} ({size} bytes)");
    }
}
```

C functions return `NULL` for "nothing"; check a returned pointer with `as u64 != 0` before using it. (For environment variables, [`process::env`](/reference/std/process/) does all this for you.)

## Variadic functions

Writing `...` as the last parameter declares a C variadic function such as `printf`. Extra arguments must be values C can accept: primitive numbers and characters, pointers, or string literals passed as `cstr`. A Blom `string` variable, struct, enum, interface, array or slice is rejected; convert it explicitly first. `f32` values are promoted to `f64` and small integers to `i32`, as C expects.

```blom
fun @native printf(format: cstr, ...) -> i32;

fun @public main() {
    printf("%d items at %.2f each\n", 3, 1.5);
    printf("%s and %c\n", "text", 'c');
}
```

Variadic parameters only exist for native functions. In Blom code, prefer [interpolation](/language/strings/#interpolation), which checks the types for you: `io::println("{count} items")`.

## Symbol names and `@nomangle`

Because Blom has overloading and modules, it encodes the parameter types and module path into each function's symbol name, in a C++-like scheme: `add(i32, i32) -> i32` becomes `_Z3addii_Ri`, and `io::print(string)` from the standard library becomes something like `_ZN3std2io5print...`. You'll see these names in `blom ir` and `blom asm` output and in debuggers and profilers; the [`blomprism`](/reference/cli/#blomprism) tool turns them back into readable signatures.

`@native` functions and `main` keep their plain names. To give one of your own functions a plain symbol name, mark it `@nomangle`:

```blom
import std/io;

fun @nomangle checksum(value: i64) -> i64 {
    return value * 31 + 7;
}

fun @public main() {
    io::println(checksum(10)); // 317; the symbol is called `checksum`
}
```

A `@nomangle` function can't be overloaded, since all overloads would get the same symbol.

## What you can't do yet

- Link other C libraries or your own C files: `blom build` links only `libc` and `libm`.
- Pass Blom functions to C as callbacks: there are no function pointers.
- Use C global variables or macros (`errno`, `stdout`, `EOF`); call functions that return them instead, as `io::flush` does with `fflush`.
