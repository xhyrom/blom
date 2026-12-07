---
title: Interfaces
description: Declaring behavior, constraining generics and using values with dynamic method dispatch.
---

An interface describes a set of methods. Blom uses them both as constraints on generics and as value types with dynamic dispatch.

The syntax follows Kotlin: declare conformance on the struct, and keep methods in the usual `fun Type::method(...)` form. There are no `impl` blocks.

## Declaring an interface

Methods in an interface omit the receiver; it is implicit:

```blom nocheck
interface Shape {
    fun area() -> f64;
    fun name() -> string;
}
```

A struct lists the interfaces it implements after `:` and defines the methods separately:

```blom
import std/io::{println};

interface Shape {
    fun area() -> f64;
    fun name() -> string;
}

struct Circle : Shape {
    radius: f64,
}

fun Circle::area(self: Circle) -> f64 {
    return 3.0 * self.radius * self.radius;
}

fun Circle::name(self: Circle) -> string {
    return "circle";
}

fun @public main() {
    val circle = Circle { radius: 2.0 };
    println("{circle.name()}: {circle.area()}"); // circle: 12
}
```

The compiler checks that every interface method exists with matching parameter and return types. A missing method produces an error that includes the signature to add.

An interface method can be implemented with `self: Circle` or `self: Circle*`; use a pointer when the method changes the receiver. Export an interface and the methods used from other modules with `@public`.

## Bounds on generics

Use an interface after a type parameter to require its behavior:

```blom nocheck
fun total_area<T : Shape>(shapes: []T) -> f64 {
    var total = 0.0;
    for shape in shapes {
        total += shape.area();
    }
    return total;
}
```

Generic structs and enums can have bounds too:

```blom nocheck
struct Map<K : Hashable, V> {
    // ...
}
```

A bound is checked at the use site. Structs must explicitly declare their interfaces; merely having methods with the right names is not enough.

## Interface values

An interface is also a type. A pointer to a conforming struct converts to that interface, and calls are dispatched through a vtable:

```blom
import std/io::{println};
import std/collections::List;

interface Shape {
    fun area() -> f64;
}

struct Circle : Shape { radius: f64 }
struct Square : Shape { side: f64 }

fun Circle::area(self: Circle) -> f64 {
    return 3.0 * self.radius * self.radius;
}

fun Square::area(self: Square*) -> f64 {
    return self.side * self.side;
}

fun @public main() {
    var circle = Circle { radius: 1.0 };
    var square = Square { side: 2.0 };

    var shapes = List<Shape>::new();
    shapes.push(&circle);
    shapes.push(&square);

    var total = 0.0;
    for shape in shapes {
        total += shape.area();
    }
    println(total); // 7
    shapes.free();
}
```

An interface value is a `{data, vtable}` pair. It points to the original struct; converting does not copy or allocate. Consequently, a pointer-receiver method changes the original value.

Assigning a struct value directly is an error. Pass `&value`, or make an explicit heap copy:

```blom nocheck
import std/mem;

var shapes = List<Shape>::new();
shapes.push(mem::boxed(Square { side: 3.0 }));
```

Heap copies made with `mem::boxed` are owned by your program; release them with `mem::free` when they are no longer needed. A zero-initialized interface value has no target, and calling one of its methods aborts with `blom: method called on an empty interface value`.

Interface values work in collections and as generic arguments. For example, `shapes.as_slice()` on a `List<Shape>` produces `[]Shape`, which a generic function bounded by `Shape` accepts with `T = Shape`.

## Built-in interfaces

The compiler knows three interfaces without an import:

| Interface | Required methods | Purpose |
| --- | --- | --- |
| `Equatable<T>` | `equals(other: T) -> bool` | equality |
| `Comparable<T>` | `compare(other: T) -> i32` | ordering: negative, zero or positive |
| `Hashable` | `hash() -> u64`, `equals(other: Self) -> bool` | keys for `Map` and `Set` |

Automatic conformance is interface-specific:

- `Equatable`: numeric types, `char`, `bool`, `string` and pointers.
- `Comparable`: numeric types, `char` and `string`, but not `bool`.
- `Hashable`: integer types, `char`, `bool` and `string`; **not** `f32`, `f64` or pointers.

Structs declare conformance explicitly:

```blom nocheck
import std/hash;

struct Version : Comparable<Version>, Equatable<Version> {
    major: i64,
}

struct Cell : Hashable {
    row: i32,
    column: i32,
}

fun Cell::hash(self: Cell) -> u64 {
    return hash::combine(self.row as u64, self.column as u64);
}

fun Cell::equals(self: Cell, other: Cell) -> bool {
    return self.row == other.row && self.column == other.column;
}
```

On structs, `==` and `!=` call `equals`; `<`, `<=`, `>` and `>=` call `compare`. See [Operators](/language/operators/) and [`std/hash`](/reference/std/collections/#hashing-your-own-keys).
