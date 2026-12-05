---
title: std/io
description: Printing to standard output and reading from standard input.
---

```blom nocheck
import std/io;
```

Console input and output. Standard output is buffered by the C library; `io::flush()` pushes it out, for example before a long pause.

## Example

```blom new
import std/io;

fun @public main() {
    io::print("Enter a number: ");
    io::flush();

    var n: i64;
    if io::read_i64(&n) {
        val square = n * n;
        io::println("{n} squared is {square}");
    } else {
        io::println("that's not a number");
    }
}
```

## Printing

`print` and `println` have an overload for each of these types, so they print anything you hand them. `println` adds a newline.

| Signature | Description |
| --- | --- |
| `fun print(text: string)` | writes the text |
| `fun print(value: i32)`, `i64`, `u32`, `u64` | writes the number in decimal |
| `fun print(value: f64)` | writes the number in C's `%g` style: `2.5`, `1e+20` |
| `fun print(value: bool)` | writes `true` or `false` |
| `fun print(value: char)` | writes the byte |
| `fun println()` | writes a newline |
| `fun println(text: string)` and the same types as `print` | writes the value followed by a newline |
| `fun flush()` | writes out everything buffered for standard output |

Smaller types are widened to fit: an `i8` or `u16` prints through the `i32` overload, an `f32` through `f64`.

To print several values, or to control the format, use [interpolation](/language/strings/#interpolation):

```blom new
import std/io;

fun @public main() {
    val name = "pi";
    val value = 3.14159;
    io::println("{name} = {value:.2}"); // pi = 3.14
}
```

## C output functions

These are C's functions, declared `@native`. They take `cstr`; string literals convert automatically.

| Signature | Description |
| --- | --- |
| `fun printf(format: cstr, ...) -> i32` | C's formatted printing |
| `fun puts(text: cstr) -> i32` | writes a C string and a newline |
| `fun putchar(c: i32) -> i32` | writes one byte |
| `fun getchar() -> i32` | reads one byte; `-1` at the end of the input |

## Reading input

| Signature | Description |
| --- | --- |
| `fun read_i64(result: i64*) -> bool` | reads an integer into `result`, skipping leading whitespace; `false` if there wasn't one |
| `fun read_f64(result: f64*) -> bool` | reads a floating point number into `result`; `false` if there wasn't one |
| `fun read_line(buffer: u8*, size: i32) -> i32` | reads one line, without the newline, into `buffer`, which holds `size` bytes including a terminating NUL. Returns the line's length, or `-1` at the end of the input. A longer line is cut off |

```blom new
import std/io;
import std/mem;
import std/string;

fun @public main() {
    val buffer = mem::alloc(256) as u8*;
    var count = 0;
    while io::read_line(buffer, 256) >= 0 {
        val line = string::from_cstr(buffer as cstr);
        if line.trim().len() > 0 {
            count += 1;
        }
    }
    io::println("{count} non-empty lines");
    mem::free(buffer);
}
```
