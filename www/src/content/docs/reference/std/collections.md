---
title: Collections and hashing
description: List, Map, Set and Deque, plus Hashable keys and std/hash.
---

The collections live under `std/collections`. Import the facade or individual implementation modules:

```blom nocheck
import std/collections::{List, Map, Set, Deque};
```

The collections own their backing allocations. Call `free()` when finished with one; `defer list.free();` right after creating it keeps that call next to the allocation (see [Deferred cleanup](/language/defer/)). They do not free heap allocations stored inside their elements.

## List

`List<T>` is a growable, contiguous array.

```blom
import std/io::{println};
import std/collections::List;

fun @public main() {
    var numbers = List<i64>::new();
    numbers.push(3);
    numbers.push(1);
    numbers.push(2);
    numbers.sort();

    for number in numbers {
        println(number); // 1, then 2, then 3
    }
    numbers.free();
}
```

`new()` starts empty, `with_capacity(n)` reserves space and `from(slice)` copies a slice or array. `len`, `is_empty`, `reserve`, `push`, `pop`, `get`, `set`, `at`, `first`, `last`, `insert`, `remove`, `index_of`, `contains`, `remove_value`, `reverse`, `sort`, `clear`, `as_slice` and `free` cover the common operations.

Indexing and access are bounds checked. `at` returns `T*` for in-place changes; `pop` on an empty list fails the bounds check. The slice from `as_slice()` remains valid only until the list grows.

`contains`, `index_of` and `remove_value` use `==`; `sort` uses `<`. For structs these operators call the `equals` and `compare` methods.

## Map

`Map<K : Hashable, V>` is an open-addressed hash map. Iteration order is unspecified.

```blom
import std/io::{println};
import std/collections::Map;

fun @public main() {
    var ages = Map<string, i64>::new();
    ages.insert("ada", 36);
    ages.insert("ada", 37); // replaces the old value

    var age: i64 = 0;
    if ages.get("ada", &age) {
        println(age); // 37
    }
    println(ages.get_or("grace", 0)); // 0

    for entry in ages {
        println("{entry.key}: {entry.value}");
    }
    ages.free();
}
```

`insert` returns whether the key was new. `get(key, &value)` copies a result and returns whether the key exists; `get_or` supplies a fallback. `find` returns `V*` or a null pointer, while `entry(key, fallback)` inserts a missing key and returns a pointer to its value:

```blom nocheck
*counts.entry(word, 0) += 1;
```

`contains`, `remove`, `clear`, `len`, `is_empty`, iteration over `Entry<K, V>` and `free` complete the main interface.

## Set

`Set<T : Hashable>` stores unique values using the same hashing rules as a map.

```blom
import std/io::{println};
import std/collections::Set;

fun @public main() {
    var seen = Set<string>::new();
    println(seen.insert("blom")); // true
    println(seen.insert("blom")); // false
    println(seen.contains("blom")); // true
    seen.free();
}
```

Use `from(slice)` to copy values, and `insert`, `contains`, `remove`, `clear`, `len`, `is_empty`, iteration and `free` to work with them. `union`, `intersection` and `difference` each return a new set; free both the inputs and the result when appropriate. Iteration order is unspecified.

## Deque

`Deque<T>` is a double-ended queue backed by a growable ring buffer. Pushing and popping at either end takes constant amortized time.

```blom
import std/io::{println};
import std/collections::Deque;

fun @public main() {
    var queue = Deque<i64>::new();
    queue.push_back(2);
    queue.push_front(1);
    queue.push_back(3);

    while !queue.is_empty() {
        println(queue.pop_front()); // 1, then 2, then 3
    }
    queue.free();
}
```

The interface includes `push_front`, `push_back`, `pop_front`, `pop_back`, `front`, `back`, `get`, `clear`, `len`, `is_empty`, iteration and `free`. Peeking or popping an empty deque fails the bounds check.

## Hashing your own keys

Integer types, `char`, `bool` and `string` implement `Hashable`. Floating-point types and pointers do not, so `Map<f64, V>` is rejected. A struct must declare it and provide `hash` and `equals`:

```blom
import std/io::{println};
import std/collections::Set;
import std/hash;

struct Cell : Hashable {
    row: i32,
    column: i32,
}

fun Cell::hash(self: Cell) -> u64 {
    return hash::combine(self.row.hash(), self.column.hash());
}

fun Cell::equals(self: Cell, other: Cell) -> bool {
    return self.row == other.row && self.column == other.column;
}

fun @public main() {
    var cells = Set<Cell>::new();
    cells.insert(Cell { row: 1, column: 2 });
    println(cells.contains(Cell { row: 1, column: 2 })); // true
    cells.free();
}
```

Equal keys must produce equal hashes. Hash all fields used by `equals`; leaving one out is legal but increases collisions. Importing `std/hash` supplies `hash()` for integer types, `char`, `bool` and strings.

`hash::mix` scrambles one `u64`, `hash::combine(a, b)` combines two hashes and `hash::bytes(text)` implements FNV-1a for strings. These helpers are declared in `std/hash`.

See [Interfaces](/language/interfaces/) for the `Hashable` contract and [Generics](/language/generics/) for bounds.
