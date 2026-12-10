---
title: Functions
description: Declaring and calling functions, return values, void, overloading, recursion and infix calls.
---

Functions are declared with `fun`, a name, typed parameters and an optional return type after `->`:

```blom
import std/io;

fun add(a: i32, b: i32) -> i32 {
    return a + b;
}

fun greet(name: string) {
    io::println("Hello, {name}!");
}

fun @public main() {
    io::println(add(2, 3));
    greet("Blom");
}
```

Functions can be declared in any order; `main` can call a function defined below it.

## Parameters

Every parameter needs a type. Arguments are passed by value: numbers, pointers and even whole structs are copied, so assigning to a parameter doesn't change the caller's variable. To let a function change something, pass a [pointer](/language/pointers/).

Arguments are converted to the parameter type with the same [implicit conversions](/language/types/#implicit-conversions) as assignments, so an `i32` can be passed for an `i64` or `f64` parameter. A mismatch is reported at the call:

```blom fails
fun twice(n: i32) -> i32 {
    return n * 2;
}

fun @public main() {
    twice("two"); // Error: ... expects argument 1 to be of type 'i32', but got 'string'
}
```

## Named and default arguments

Parameters at the end of a declaration can have default expressions. Callers can omit them or provide arguments by name:

```blom
import std/io;

fun connect(host: string, port: i32 = 8080, timeout: i64 = 30 * 1000) {
    io::println("{host}:{port}/{timeout}");
}

fun @public main() {
    connect("localhost");                    // localhost:8080/30000
    connect("localhost", timeout: 5);        // localhost:8080/5
    connect(timeout: 5, host: "server");    // server:8080/5
}
```

Defaults must be trailing: `fun f(a: i32 = 1, b: i32)` is rejected. In a call, positional arguments come first; a positional argument cannot follow a named one. Names must be unique and must name a declared parameter, and every required parameter must be supplied.

Default expressions are evaluated **once per call**, not at declaration time. They can contain literals, arithmetic and other function calls, but cannot refer to parameters or `self`. They are resolved in declaration scope, never by capturing a caller's locals. At a generic call, their types are substituted like the rest of the declaration. An omitted default does not help infer type arguments, so `f<i32>()` may be necessary when no supplied argument determines `T`.

Named and default arguments work with ordinary functions, methods, static methods, native declarations and interface methods. A dynamic interface call uses the names and defaults from the interface. The receiver cannot be passed as `self:`, C variadic functions accept only positional arguments, and enum variant constructors remain positional.

The analyzer maps arguments into declaration order before code generation. They are evaluated once, from left to right in that order; defaults are inserted in place. No additional heap allocation or symbol-name change is involved.

## Return values and void

A function without `-> Type` returns nothing (its return type is `void`). It can use a bare `return;` to leave early, but returning a value from it is an error. You can't store the result of a `void` call in a variable.

A function with a return type must `return` a value on every path through it. There is no implicit return: unlike other [blocks](/language/control-flow/#block-expressions), a function body's final expression still needs `;` and a `return`. The exception is `main`, which returns `0` when it has no return type.

Returned values use the same conversions as assignments and arguments, including numeric widening and pointers to structs becoming [interface values](/language/interfaces/#interface-values). A `return` inside any `match` arm contributes to returning on every path because matches are exhaustive.

## Recursion

Functions can call themselves:

```blom
import std/io;

fun fib(n: i64) -> i64 {
    if n < 2 {
        return n;
    }
    return fib(n - 1) + fib(n - 2);
}

fun @public main() {
    for i in 0..10 {
        val result = fib(i);
        io::println("fib({i}) = {result}");
    }
}
```

## Overloading

Several functions may share a name if their parameter types differ. The compiler uses the overload whose parameter types match the arguments exactly; if there is none, it takes the first one, in declaration order, that accepts the arguments after implicit conversions. This is how `io::println` prints any primitive type.

```blom
import std/io;

fun describe(value: i32) {
    io::println("an i32: {value}");
}

fun describe(value: f64) {
    io::println("an f64: {value}");
}

fun describe(value: string) {
    io::println("a string: {value}");
}

fun area(radius: f64) -> f64 {
    return 3.14159 * radius * radius;
}

fun area(width: f64, height: f64) -> f64 {
    return width * height;
}

fun @public main() {
    describe(42);
    describe(2.5);
    describe("hi");
    io::println(area(1.0));
    io::println(area(2.0, 3.0));
}
```

When no overload matches, the error lists all candidates. Overloads can't differ only in their return type.

## Methods and static functions

A function whose name is `Type::name` belongs to a type. With a first parameter called `self` it's a method, called as `value.name()`; without one it's a static function, called as `Type::name()`. Both are described in [Structs and methods](/language/structs/#methods), including methods on primitive types such as `5.squared()`.

## Infix functions

A function marked `@infix` with exactly two parameters can also be called by writing its name between its arguments:

```blom
import std/io;

fun @infix max(a: i32, b: i32) -> i32 {
    if a > b {
        return a;
    }
    return b;
}

fun @public main() {
    io::println(max(3, 9));            // 9: a normal call still works
    io::println(3 max 9);              // 9
    io::println(1 + 2 max 2 * 1);      // (1 + 2) max (2 * 1) = 3
    io::println(1 max 5 max 3);        // left associative: (1 max 5) max 3 = 5
    io::println(3 max 2 == 3);         // comparisons bind looser: true
}
```

Infix calls bind tighter than comparisons and looser than arithmetic and shifts (see the [precedence table](/language/operators/#precedence)), and chains are evaluated left to right. The name can be module-qualified: if a module `ops` declares `fun @public @infix minus(a: i32, b: i32) -> i32`, you can write `10 ops::minus 4`.

Only `@infix` functions can be called this way. Calling a plain function infix is an error (`'plain' is not an infix function`), and so is an `@infix` function that doesn't have exactly two parameters.

## Visibility and native functions

- `@public` makes a function callable from other modules; see [Modules](/language/modules/).
- `@native` declares a C function without a body; see [Calling C](/language/calling-c/).
