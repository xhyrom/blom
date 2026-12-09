---
title: Arrays and slices
description: Fixed-size arrays, slices, indexing, bounds checks, slicing and looping.
---

Blom has two sequence types:

- `[N]T` is a **fixed-size array** of `N` elements of type `T`, for example `[3]i32`. The size is part of the type, and the elements are stored inline, like the fields of a struct.
- `[]T` is a **slice**: a view of some elements that live elsewhere, in an array or in heap memory. It's a pointer plus a length.

## Arrays

An array literal lists its elements in brackets. An array declared with a type and no value is zeroed:

```blom
import std/io;

fun @public main() {
    val primes = [2, 3, 5, 7, 11];   // [5]i32
    var grid: [8]i32;                // eight zeros
    grid[3] = 42;

    val count = primes.len();
    val first = primes[0];
    val cell = grid[3];
    io::println("{count} primes, starting with {first}; grid[3] = {cell}");
}
```

`a.len()` is the number of elements, as an `i64`. Elements of a `var` array can be assigned: `grid[3] = 42;`.

Arrays are values, just like structs: assigning an array or passing it to a function copies all its elements.

```blom
import std/io;

fun @public main() {
    var a = [1, 2, 3];
    var b = a;          // a copy
    b[0] = 100;
    io::println(a[0]);  // 1
    io::println(b[0]);  // 100
}
```

Copying is cheap for small arrays. For big ones, or to let a function change the elements, pass a slice instead.

## Bounds checks

Indexing an array or a slice checks the index. An index outside `0..len` stops the program with a message on standard error:

```text
index 5 out of bounds for length 3
```

Indexing a raw pointer, `p[i]`, is not checked; see [Pointers](/language/pointers/#pointer-arithmetic).

## Slices

`a[i..j]` takes the elements from `i` up to, but not including, `j`, and gives a slice `[]T`. Like for strings, either end can be left out, and `a[..]` is a slice of everything. A slice doesn't copy anything: it points into the array, so writing through it changes the array.

Slices are the way to pass "some number of elements" to a function, whatever array they come from:

```blom
import std/io;

fun sum(values: []i32) -> i32 {
    var total = 0;
    for v in values {
        total += v;
    }
    return total;
}

fun double_all(values: []i32) {
    for i, v in values {
        values[i] = v * 2;
    }
}

fun @public main() {
    var numbers = [1, 2, 3, 4, 5, 6];
    val all = sum(numbers[..]);
    val middle = sum(numbers[2..4]);
    io::println("sum {all}, middle {middle}");  // sum 21, middle 7

    double_all(numbers[..3]);
    io::println(numbers[2]);                    // 6
}
```

A slice is only valid while the memory it points to is. Don't return a slice of a local array from a function: the array is gone when the function returns.

## Slices of heap memory

For sizes known only at run time, allocate memory with [`std/mem`](/reference/std/mem/) and slice the pointer with `p[0..n]`. You get bounds-checked indexing and `for ... in` on heap memory:

```blom
import std/io;
import std/mem;

fun @public main() {
    val n = 20;
    val buffer = mem::zeroed(n as u64 * sizeof(i64)) as i64*;
    val fib = buffer[0..n];

    fib[1] = 1;
    for i in 2..fib.len() {
        fib[i] = fib[i - 1] + fib[i - 2];
    }

    val last = fib[n - 1];
    io::println("fib(19) = {last}");  // fib(19) = 4181
    mem::free(buffer);
}
```

`.ptr()` gives the pointer back from an array or a slice, for example to free memory or pass the elements to C.

## Looping

`for x in a` visits each element, `for i, x in a` also gives the `i64` position. See [`for ... in`](/language/control-flow/#for--in). The loop variable is a copy of the element; to change an element, assign through the index as `double_all` does above.

## Arrays in structs

An array can be a struct field. It's stored inside the struct and copied with it:

```blom
import std/io;

struct Board {
    cells: [9]char,
}

fun Board::show(self: Board*) {
    for row in 0..3 {
        for column in 0..3 {
            io::print(self.cells[row * 3 + column]);
        }
        io::println();
    }
}

fun @public main() {
    var board = Board {};
    for i in 0..9 {
        board.cells[i] = '.';
    }
    board.cells[4] = 'X';
    board.show();
}
```

## What's not there (yet)

- Fixed-size arrays don't grow or have `push`. Use [`List<T>`](/reference/std/collections/#list) for a growable collection, heap memory plus [`mem::resize`](/reference/std/mem/) for manual storage, or a `string::Builder` for text.
- Arrays and slices can't be compared with `==`; compare their elements.
