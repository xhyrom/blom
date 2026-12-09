---
title: std/mem
description: Heap allocation, copying and comparing memory.
---

```blom nocheck
import std/mem;
```

Heap memory. The allocation functions never return null: if the system runs out of memory, they print `blom: out of memory allocating N bytes` to standard error and abort the program. Memory isn't freed automatically; call `mem::free` when you're done, typically with [`defer mem::free(pointer);`](/language/defer/) right after the allocation.

## Example

```blom
import std/io;
import std/mem;

fun @public main() {
    val count: u64 = 10;
    val numbers = mem::zeroed(count * sizeof(i64)) as i64*;

    for var i = 0; i < 10; i += 1 {
        *(numbers + i) = i * i;
    }

    // make room for 10 more, keeping the first 10
    val more = mem::resize(numbers, 2 * count * sizeof(i64)) as i64*;
    mem::copy(more + 10, more, count * sizeof(i64));

    io::println(*(more + 19));                                   // 81
    io::println(mem::equal(more, more + 10, count * sizeof(i64))); // true
    mem::free(more);
}
```

## Allocation

| Signature | Description |
| --- | --- |
| `fun alloc(size: u64) -> void*` | `size` bytes of uninitialized memory |
| `fun zeroed(size: u64) -> void*` | `size` bytes set to zero |
| `fun resize(pointer: void*, size: u64) -> void*` | grows or shrinks an allocation to `size` bytes, keeping its contents; the old pointer is no longer valid |
| `fun free(pointer: void*)` | releases memory from `alloc`, `zeroed`, `resize` or `boxed` (C's `free`) |
| `fun boxed<T>(value: T) -> T*` | copies a value into a new heap allocation and returns its pointer |

`boxed` is useful when an [interface value](/language/interfaces/#interface-values) must own a heap copy instead of pointing to a local variable. The copy is explicit; converting a pointer to an interface does not allocate.

Compute sizes with `sizeof`: `mem::alloc(n * sizeof(Vec2))`, and cast the result to the pointer type you need. To work with the memory as a bounds-checked [slice](/language/arrays/#slices-of-heap-memory), slice the pointer: `p[0..n]`.

## Copying and comparing

| Signature | Description |
| --- | --- |
| `fun copy(destination: void*, source: void*, size: u64)` | copies `size` bytes; the regions must not overlap |
| `fun move(destination: void*, source: void*, size: u64)` | copies `size` bytes between regions that may overlap |
| `fun set(destination: void*, value: u8, size: u64)` | fills `size` bytes with `value` |
| `fun equal(a: void*, b: void*, size: u64) -> bool` | whether two regions hold the same `size` bytes |

## Null pointers

| Signature | Description |
| --- | --- |
| `fun null() -> void*` | the null pointer |
| `fun is_null(pointer: void*) -> bool` | whether `pointer` is null |

Any pointer type converts to `void*` when passed to these functions.
