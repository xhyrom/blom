---
title: Generics
description: Generic structs, functions and methods, type inference and interface bounds.
---

Generics let one declaration work with many types. The compiler creates a concrete instance for each set of type arguments before code generation (monomorphization); there is no runtime type-erasure machinery.

## Generic structs

Put type parameters after the struct or enum name:

```blom nocheck
struct Pair<T> {
    first: T,
    second: T,
}

enum Option<T> {
    None,
    Some(T),
}
```

Use the arguments in fields, function signatures and bodies. Construct an instance by supplying its arguments:

```blom
import std/io::{println};

struct Pair<T> {
    first: T,
    second: T,
}

fun @public main() {
    val numbers = Pair<i32> { first: 10, second: 20 };
    val words = Pair<string> { first: "hello", second: "world" };
    println(numbers.first + numbers.second); // 30
    println(words.first);                    // hello
}
```

## Generic functions

A function declares its parameters after its name. They can usually be inferred from the ordinary arguments:

```blom
import std/io::{println};

fun largest<T>(left: T, right: T) -> T {
    if left > right {
        return left;
    }
    return right;
}

fun @public main() {
    println(largest(3, 7));       // 7
    println(largest(2.5, 1.25));  // 2.5
}
```

Write them explicitly when inference needs help:

```blom nocheck
largest<i64>(3, 7);
```

Untyped numeric literals adapt to typed arguments where possible. Both arguments still have to satisfy the operations the body uses.

## Methods on generic types

Methods repeat the owner's parameters after the type name:

```blom nocheck
fun Pair<T>::swap(self: Pair<T>*) {
    val temporary = self.first;
    self.first = self.second;
    self.second = temporary;
}

fun Pair<T>::sum(self: Pair<T>) -> T {
    return self.first + self.second;
}
```

Calling a static generic function needs the owner's arguments because there are no receiver arguments to infer them from:

```blom nocheck
var numbers = List<i32>::new();
numbers.push(4);
numbers.push(8);
```

The standard library's [`List<T>`](/reference/std/collections/#list), [`Map<K, V>`](/reference/std/collections/#map), [`Option<T>`](/reference/std/option-result/) and [`Result<T, E>`](/reference/std/option-result/) are ordinary generic declarations, not compiler special cases.

## Interface bounds

A bound states what a type argument must implement:

```blom nocheck
fun largest<T : Comparable<T>>(left: T, right: T) -> T {
    if left.compare(right) > 0 {
        return left;
    }
    return right;
}

struct Map<K : Hashable, V> {
    // ...
}
```

Bounds are checked where the generic is used. Using a key that does not implement `Hashable`, for example, reports the problem at `Map<YourType, Value>` rather than deep inside the map implementation.

See [Interfaces](/language/interfaces/) for declarations, the built-in `Comparable`, `Equatable` and `Hashable`, and interface values.

## Instances and symbols

Each distinct instance has its own concrete declaration and machine code. Instances are created on demand while the analyzer checks the program; generic templates themselves are not emitted as callable functions.

Use QBE 1.3 or newer for full symbols. The driver detects older QBE versions and shortens long mangled names as a compatibility fallback, but such shortened symbols cannot be demangled.
