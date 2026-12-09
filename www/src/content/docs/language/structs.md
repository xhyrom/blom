---
title: Structs and methods
description: Declaring structs, struct literals, copies, methods, self, static functions and methods on primitive types.
---

A struct groups named fields into one type:

```blom nocheck
struct Vec2 {
    x: f64,
    y: f64,
}
```

Fields are separated by commas, and a trailing comma is allowed. A field can be any type, including another struct, a fixed-size array (`cells: [9]u8`) or a pointer (also to the struct itself, which is how linked lists are built). Structs have the same memory layout as the equivalent C struct, so they can be passed to and returned from C functions.

## Struct literals

Create a value by naming the struct and giving its fields. Fields you leave out are zero, so `Vec2 {}` is the origin:

```blom
import std/io;

struct Vec2 {
    x: f64,
    y: f64,
}

struct Particle {
    id: i32,
    alive: bool,
    position: Vec2,
    velocity: Vec2,
}

fun @public main() {
    val origin = Vec2 {};
    var p = Particle { id: 7, velocity: Vec2 { x: 1.0, y: 0.5 } };

    p.position.x += 2.0;   // fields of fields

    val id = p.id;
    val alive = p.alive;
    val x = p.position.x;
    io::println("particle {id}, alive: {alive}, x = {x:.1}"); // particle 7, alive: false, x = 2.0
    io::println(origin.y);                                     // 0
}
```

A field that doesn't exist (`Vec2 { z: 1.0 }`) is an error. A variable declared with a struct type and no value, `var v: Vec2;`, is zeroed too.

## Structs are values

Assigning a struct, passing it to a function or returning it copies all its fields. The copy is independent of the original:

```blom
import std/io;

struct Vec2 {
    x: f64,
    y: f64,
}

fun @public main() {
    var v = Vec2 { x: 3.0, y: 4.0 };
    var copy = v;
    copy.x = 0.0;
    io::println(v.x);    // 3: the original is unchanged
    io::println(copy.x); // 0
}
```

Fields of a `val` struct can't be assigned. Arithmetic operators aren't defined for structs, but `==`/`!=` and ordering comparisons use the `equals` and `compare` methods described in [Operators](/language/operators/). [Arrays](/language/arrays/) are copied on assignment too.

## Pointers to structs

Fields are reached through a pointer with the same `.`, without dereferencing first. This is how functions change a struct they were given:

```blom
import std/io;

struct Counter {
    count: i64,
}

fun reset(counter: Counter*) {
    counter.count = 0;     // same as (*counter).count = 0
}

fun @public main() {
    var c = Counter { count: 41 };
    c.count += 1;
    io::println(c.count);  // 42
    reset(&c);
    io::println(c.count);  // 0
}
```

## Methods

A method is a function named `Type::name` whose first parameter is called `self`. Call it with a dot on a value of that type:

```blom
import std/io;
import std/math;

struct Vec2 {
    x: f64,
    y: f64,
}

// self by value: works on a copy
fun Vec2::length(self: Vec2) -> f64 {
    return math::sqrt(self.x * self.x + self.y * self.y);
}

// self by pointer: can change the struct
fun Vec2::scale(self: Vec2*, factor: f64) {
    self.x *= factor;
    self.y *= factor;
}

fun @public main() {
    var v = Vec2 { x: 3.0, y: 4.0 };
    io::println(v.length()); // 5
    v.scale(2.0);
    io::println(v.length()); // 10
}
```

`self` can be the struct itself or a pointer to it; the call takes the address or dereferences as needed, so `v.scale(2.0)` passes `&v`. Use a pointer when the method modifies the struct, or to avoid copying a large one.

A method that returns `self` as a pointer can be chained:

```blom
import std/io;

struct Counter {
    count: i64,
}

fun Counter::bump(self: Counter*) -> Counter* {
    self.count += 1;
    return self;
}

fun @public main() {
    var counter = Counter {};
    counter.bump().bump().bump();
    io::println(counter.count); // 3
}
```

Calling a method the type doesn't have is an error (`Type 'Vec2' has no method 'normalize'`).

## Static functions

A `Type::name` function without a `self` parameter is a static function. It's called with the type name, and is the usual way to write constructors:

```blom
import std/io;

struct Vec2 {
    x: f64,
    y: f64,
}

fun Vec2::new(x: f64, y: f64) -> Vec2 {
    return Vec2 { x: x, y: y };
}

fun Vec2::add(self: Vec2, other: Vec2) -> Vec2 {
    return Vec2 { x: self.x + other.x, y: self.y + other.y };
}

fun @public main() {
    val sum = Vec2::new(1.0, 2.0).add(Vec2::new(0.5, 0.5));
    val x = sum.x;
    val y = sum.y;
    io::println("({x:.1}, {y:.1})"); // (1.5, 2.5)
}
```

## Methods on primitive types

Methods can be declared on primitive types too, and called on variables and literals alike:

```blom
import std/io;

fun i32::squared(self: i32) -> i32 {
    return self * self;
}

fun i32::clamp(self: i32, low: i32, high: i32) -> i32 {
    if self < low {
        return low;
    }
    if self > high {
        return high;
    }
    return self;
}

fun @public main() {
    val n = 7;
    io::println(n.squared());       // 49
    io::println(5.squared());       // 25
    io::println(42.clamp(0, 10));   // 10
}
```

[`std/math`](/reference/std/math/) uses this for `abs`, `min`, `max` and `clamp`, so with it imported you can write `x.abs()` or `(-5).abs()`. Static functions on primitives work the same way: `math::i64::max()` is the largest `i64`.

## Generics and interfaces

Structs can take type parameters and declare interface conformance after `:`:

```blom nocheck
struct Cell : Hashable {
    row: i32,
    column: i32,
}

struct List<T> {
    items: T*,
    length: i64,
    capacity: i64,
}
```

See [Generics](/language/generics/) and [Interfaces](/language/interfaces/) for inference, bounds and interface values.

## Structs in other modules

A struct is private to its module unless it's declared `struct @public Name`. Its methods need their own `@public` to be callable from outside. From another module, the type is written with the module prefix:

```blom
import std/io;
import std/random;

fun @public main() {
    var rng: random::Random = random::Random::new(42);
    io::println(rng.range(1, 7)); // a number from 1 to 6
}
```

See [Modules](/language/modules/) for the details.
