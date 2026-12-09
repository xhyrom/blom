---
title: Pointers
description: Taking addresses, dereferencing, pointer arithmetic, sizeof and heap memory.
---

A pointer holds the address of a value. Pointer types are written with a `*` after the type: `i32*` points to an `i32`, `u8**` to a pointer to a `u8`, `Vec2*` to a struct, and `void*` to memory of no particular type.

## Address of and dereference

`&x` takes the address of a variable (or of a field, `&v.x`). `*p` reads the value a pointer points to, and `*p = value` writes it:

```blom
import std/io;

fun set(target: i32*, value: i32) {
    *target = value;
}

fun @public main() {
    var a = 5;
    val p = &a;
    set(p, 99);
    io::println(a);   // 99
    *p += 1;
    io::println(*p);  // 100
}
```

Passing a pointer is how a function changes a value owned by its caller. You can only take the address of something stored somewhere: `&(1 + 2)` is an error ("Cannot take the address of a temporary value").

Pointers aren't checked. Dereferencing a null pointer or a pointer to freed memory crashes the program, or worse; there's no garbage collector and no borrow checker.

## Pointer arithmetic

Adding an integer `n` to a pointer moves it by `n` elements, not `n` bytes: for an `i64*`, `p + 1` is 8 bytes further. Together with `*`, this is how you index into a block of memory:

```blom
import std/io;
import std/mem;

fun @public main() {
    val numbers = mem::alloc(10 * sizeof(i64)) as i64*;

    for var i = 0; i < 10; i += 1 {
        *(numbers + i) = i * i;
    }

    var total: i64 = 0;
    for var i = 0; i < 10; i += 1 {
        total += *(numbers + i);
    }

    io::println(*(numbers + 9)); // 81
    io::println(total);          // 285
    mem::free(numbers);
}
```

Mind the parentheses: `*numbers + 9` is "the first element plus 9", while `*(numbers + 9)` is the tenth element.

`p[i]` is a shorter way to write `*(p + i)`, for reading and for assigning. Like `*(p + i)` it is **not** bounds-checked: a pointer doesn't know how much memory it points to.

```blom
import std/io;
import std/mem;

fun @public main() {
    val squares = mem::alloc(5 * sizeof(i32)) as i32*;
    for i in 0..5 {
        squares[i] = i * i;
    }
    io::println(squares[4]); // 16
    mem::free(squares);
}
```

To get the distance between two pointers, cast them to integers: `(end as u64 - start as u64)` gives the difference in bytes.

## sizeof

`sizeof(T)` is the size of a type in bytes, as a `u64`. Use it to compute how much memory to allocate:

```blom
import std/io;

struct Particle {
    id: i32,
    alive: bool,
    x: f64,
    y: f64,
}

fun @public main() {
    io::println(sizeof(i32));      // 4
    io::println(sizeof(i32*));     // 8: any pointer
    io::println(sizeof(Particle)); // 24: fields are aligned like in C
}
```

## Heap memory

There's no `new` or garbage collector. Memory on the heap comes from [`std/mem`](/reference/std/mem/) (or straight from C's `malloc`), and you free it yourself:

```blom
import std/io;
import std/mem;

struct Point {
    x: i32,
    y: i32,
}

fun @public main() {
    // room for 3 points, all zeroed
    val points = mem::zeroed(3 * sizeof(Point)) as Point*;
    defer mem::free(points); // released when main ends

    for var i = 0; i < 3; i += 1 {
        val p = points + i;
        p.x = i;
        p.y = i * 10;
    }

    io::println((points + 2).y); // 20
}
```

[`defer`](/language/defer/) keeps the `free` next to the allocation and runs it on every way out of the block, including early `return`s.

`mem::alloc` and `mem::zeroed` return `void*`; cast the result to the pointer type you need. Fields are reached through a struct pointer with a plain `.`, as in `p.x`; see [Structs](/language/structs/#pointers-to-structs).

## Null

A pointer variable without an initial value is null. There's no `null` keyword: write `0 as u64 as void*` (or `mem::null()`), and check for null with `p as u64 == 0` (or `mem::is_null(p)`).

```blom
import std/io;
import std/mem;

struct Node {
    value: i32,
    next: Node*,
}

fun @public main() {
    var third = Node { value: 3 };            // next is null
    var second = Node { value: 2, next: &third };
    var first = Node { value: 1, next: &second };

    var node = &first;
    while !mem::is_null(node) {
        io::println(node.value);
        node = node.next;
    }
}
```

## From pointers to slices

When you know how many elements a pointer points to, slice it: `p[0..n]` is a [slice](/language/arrays/) `[]T` of the first `n` elements. A slice remembers its length, so indexing it is bounds-checked and you can loop over it with `for ... in`:

```blom
import std/io;
import std/mem;

fun sum(values: []i64) -> i64 {
    var total: i64 = 0;
    for v in values {
        total += v;
    }
    return total;
}

fun @public main() {
    val count = 10;
    val data = mem::zeroed(count as u64 * sizeof(i64)) as i64*;
    val numbers = data[0..count];

    for i in 0..numbers.len() {
        numbers[i] = i * i;
    }
    val total = sum(numbers);
    io::println("sum = {total}"); // sum = 285
    mem::free(data);
}
```

Going the other way, `.ptr()` on an array, slice or string gives a pointer to its first element.
