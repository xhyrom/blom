---
title: Variables
description: val and var, mutability, type inference, zero values and scopes.
---

Variables are declared with `val` (immutable) or `var` (mutable), followed by a name, an optional type and an optional initial value.

```blom
import std/io;

fun @public main() {
    val name = "blom";     // immutable, type inferred as string
    var count: i64 = 10;   // mutable, explicit type
    count += 5;

    io::println(name);
    io::println(count);
}
```

## Mutability

A `val` can't be assigned again after its declaration, and neither can its fields:

```blom fails
fun @public main() {
    val x: i32 = 1;
    x = 2; // Error: Cannot assign twice to immutable variable 'x'
}
```

Use `var` for anything that changes: counters, accumulators, structs you modify. Function parameters behave like `var`s local to the function: you can reassign them, and the caller's value is not affected.

## Type inference

When a variable has an initial value, the type can be left out and is taken from the value:

```blom new
import std/io;

fun big() -> i64 {
    return 1 << 40;
}

fun @public main() {
    var count = 3;            // i32
    val ratio = 1.5;          // f64
    val mixed = count + ratio; // f64: the i32 is widened
    val wide = big();         // i64, the function's return type
    val name = "blom";        // string
    val letter = 'b';         // char
    val flag = count > 2;     // bool

    io::println("{count} {ratio} {mixed} {wide} {name} {letter} {flag}");
}
```

Integer literals with no other context are `i32` and float literals are `f64`. A literal that doesn't fit in an `i32` still gets type `i32` when inferred, so give large values a type:

```blom
import std/io;

fun @public main() {
    val population: i64 = 8_000_000_000;
    io::println(population);
}
```

With an explicit type, a literal takes that type: `val small: u8 = 200;` stores a `u8`, `val half: f32 = 0.5;` an `f32`.

## Zero values

A variable declared with a type but without a value starts at zero: `0` for numbers, `false` for `bool`, a null pointer for pointers, and all fields zeroed for structs.

```blom new
import std/io;

fun @public main() {
    var count: i64;
    var ratio: f64;
    count += 3;
    io::println("{count} {ratio:.1}"); // 3 0.0
}
```

A declaration needs at least a type or a value; `var nothing;` is an error. Arrays declared without a value are zeroed the same way: `var grid: [8]i32;` holds eight zeros.

## Assignment

Assignment is a statement. Besides `=` there are compound assignments for every arithmetic and bitwise operator:

```blom
import std/io;

fun @public main() {
    var x = 10;
    x += 5;   // 15
    x -= 3;   // 12
    x *= 2;   // 24
    x /= 5;   // 4
    x %= 3;   // 1
    x <<= 4;  // 16
    x |= 3;   // 19
    x &= 6;   // 2
    x ^= 7;   // 5
    x >>= 1;  // 2
    io::println(x);
}
```

You can assign to variables, to fields (`v.x = 1.0`) and through pointers (`*p = 3`).

## Scopes and shadowing

Every block (`{ ... }`) is a scope. A variable is visible from its declaration to the end of its block. Declaring a variable with the same name as an existing one shadows it until the end of the block:

```blom
import std/io;

fun @public main() {
    var a = 1;
    {
        var a = 2;    // a new variable
        a = 3;        // assigns the inner a
        io::println(a); // 3
    }
    io::println(a);   // 1
}
```

There are no global variables. Values that several functions need are passed as arguments, often as a pointer to a struct.
