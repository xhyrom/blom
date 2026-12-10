---
title: Types and literals
description: Integer, float, bool, char and string types, literals, wrapping, conversions and casts.
---

Blom is statically typed: every variable, parameter and expression has a type known at compile time.

## Primitive types

| Type | Size | Description |
| --- | --- | --- |
| `i8`, `i16`, `i32`, `i64` | 1, 2, 4, 8 bytes | signed integers |
| `u8`, `u16`, `u32`, `u64` | 1, 2, 4, 8 bytes | unsigned integers |
| `f32`, `f64` | 4, 8 bytes | floating point numbers |
| `bool` | 1 byte | `true` or `false` |
| `char` | 1 byte | a single byte, usually an ASCII character |
| `string` | 16 bytes | text: a pointer to UTF-8 bytes plus a length |
| `cstr` | 8 bytes | a C string: a pointer to NUL-terminated bytes, C's `char*` |
| `void` | – | "no value", used for functions that don't return anything and for untyped pointers (`void*`) |

On top of these there are [fixed-size arrays and slices](/language/arrays/) (`[3]i32`, `[]f64`), [pointers](/language/pointers/) (`i32*`, `void*`, `Vec2*`), [structs](/language/structs/), [enums](/language/enums/) and [interfaces](/language/interfaces/). Structs, enums, functions and methods can take [generic type parameters](/language/generics/). There are no tuples.

## Integer literals

```blom
import std/io;

fun @public main() {
    io::println(42);
    io::println(1_000_000);   // underscores are ignored
    io::println(0xff);        // hexadecimal: 255
    io::println(0b1010);      // binary: 10
    io::println(0o17);        // octal: 15
    io::println(1e3 as i32);  // whole-number scientific notation is an integer: 1000
}
```

## Float literals

A float literal has a decimal point with a digit after it, or a negative exponent: `3.14`, `0.5`, `2.5e-3`, `1.5e3`. Write `5.0`, not `5.`: `5.abs()` calls the method `abs` on the integer `5`.

## Characters and strings

Character literals use single quotes and string literals double quotes. Both understand the same escapes:

| Escape | Meaning |
| --- | --- |
| `\n`, `\t`, `\r` | newline, tab, carriage return |
| `\0` | NUL byte |
| `\a`, `\b`, `\f`, `\v` | bell, backspace, form feed, vertical tab |
| `\e` | escape (`0x1b`), handy for terminal colors |
| `\\`, `\"`, `\'` | backslash and quotes |
| `\xHH` | the byte with hex value `HH` |
| `{{`, `}}` | literal `{` and `}` in a string (a single `{` starts an [interpolation](/language/strings/#interpolation)) |

```blom
import std/io;

fun @public main() {
    io::println("tab:\there \"quoted\" back\\slash");
    io::println("\x41\x42\x43");      // ABC
    io::println('z');
    io::println("unicode is fine: žluťoučký kůň");
}
```

A `string` knows its length, can be indexed, sliced and compared with `==`, and string literals can [interpolate values](/language/strings/#interpolation): `"x = {x}"`. Strings have their own page: [Strings](/language/strings/). For talking to C there's the separate `cstr` type, covered in [Calling C](/language/calling-c/).

A `char` is a single byte. Strings hold UTF-8, so a non-ASCII character such as `ž` takes several bytes and several `char`s.

## Integer arithmetic wraps

Integer arithmetic wraps around on overflow, in the width of the type:

```blom
import std/io;

fun @public main() {
    var small: i8 = 100;
    small = small + 100;
    io::println(small as i32);  // -56

    var byte: u8 = 250;
    byte += 10;
    io::println(byte as i32);   // 4
}
```

Unsigned types use unsigned division, remainder, right shift and comparisons:

```blom
import std/io;

fun @public main() {
    var big: u32 = 4_000_000_000;
    val one: u32 = 1;
    io::println(one < big);    // true: compared as unsigned
    io::println(big / 3);      // 1333333333
    io::println(big >> 4);     // 250000000

    var minus = -7;
    io::println(minus / 2);    // -3: signed division rounds toward zero
    io::println(minus >> 1);   // -4: arithmetic shift
}
```

## Implicit conversions

A numeric conversion is implicit only when the destination can represent **every value** of the source type:

- widening within signed or unsigned integers (`i16 → i32`, `u16 → u64`),
- unsigned integers into a larger signed type (`u8 → i16`, `u32 → i64`),
- `char` as an unsigned byte (`char → u8`, `char → i16`),
- integers into a float with enough mantissa bits: up to 16-bit integers into `f32`, and up to 32-bit integers into `f64`,
- `f32 → f64`.

Signed-to-unsigned, narrowing, `f64 → f32` and float-to-integer conversions require an explicit `as`. So do `i32/u32 → f32` and `i64/u64 → f64`, which can lose precision. The same rules apply to binary arithmetic and overload selection.

```blom
import std/io;

fun @public main() {
    var signed: i32 = 300;
    var small: u8 = signed as u8; // explicit lossy conversion
    io::println(small);           // 44
}
```

Other implicit conversions include string literals to `cstr`, arrays to slices, pointers to conforming structs to [interface values](/language/interfaces/#interface-values), and pointers to or from `void*`.

An integer literal must fit its destination: `val byte: u8 = 255;` works, but `val byte: u8 = 256;` is an error. Negative literals require a signed destination; `-128` fits `i8`, while `-129` doesn't. Every value through `u64::max` fits `u64`.

Integer literals into floats must also be exactly representable: `f64 = 9007199254740993` and `f32 = 16777217` are errors, while an exactly representable power of two is allowed. Whole-number scientific literals are parsed without a lossy `float64` intermediate.

```blom
import std/io;

fun widen(x: i32) -> f64 {
    return x;           // i32 -> f64
}

fun @public main() {
    var count: i64 = 3;
    var mean: f64 = 7.5;
    io::println(mean * (count as f64)); // 22.5: i64 -> f64 is explicit

    val small: i32 = 40;
    val wide: i64 = small + 2;  // i32 -> i64
    io::println(wide);
    io::println(widen(-3));
}
```

`bool` is not a numeric type, so converting it to an integer is an error:

```blom fails
fun @public main() {
    val flag = true;
    val number: i32 = flag; // Error: Variable 'number' is declared as 'i32', but assigned a value of type 'bool'
}
```

## Casts with `as`

`value as Type` converts explicitly:

```blom
import std/io;

fun @public main() {
    val pi = 3.99;
    io::println(pi as i32);          // 3: truncates toward zero
    io::println(7 as f64 / 2);       // 3.5
    io::println(300 as u8 as i32);   // 44: keeps the low byte
    io::println(200 as i8 as i32);   // -56
    io::println('A' as i32 + 1);     // 66
    io::println(66 as char);         // B
    io::println(true as i32);        // 1
    io::println(-1 as u32);          // 4294967295
}
```

Allowed casts:

- between any numeric types, `char` and `bool` (converting to `bool` tests for non-zero),
- between pointer types, and between pointers and integers (`p as u64`, `0 as u64 as void*`),
- between `cstr` and pointers (`text as u8*`, `buffer as cstr`),
- among `string`, `[]u8` and `[]char`, which reinterprets the same pointer-and-length view without copying.

Converting between `string` and `cstr` isn't a cast, because a `string` isn't NUL-terminated in general: use `string::to_cstr` and `string::from_cstr` from [`std/string`](/reference/std/string/).

`as` binds tighter than arithmetic, so `x as f64 / 2.0` is `(x as f64) / 2.0`. Casting a `string` to `f64` or a struct to anything is an error. To turn text into a number, use `text.parse_i64(&value)` from [`std/string`](/reference/std/string/). It returns `bool` and writes the parsed number through the output pointer.
