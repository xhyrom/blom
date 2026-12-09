---
title: Examples
description: A tour of the example programs in the repository.
---

The [`examples/`](https://github.com/xhyrom/blom/tree/main/examples) directory has a handful of small, complete programs. They're run by the test suite, so they always work with the current compiler. Run any of them from the repository root:

```sh
blom run examples/mandelbrot.blom
```

## hello.blom

The smallest program: import `std/io` and print a line.

```blom
import std/io;

fun @public main() {
    io::println("Hello, Blom!");
}
```

## fizzbuzz.blom

Counting from 1 to 30 with `for`, `%` and an `if`/`else if` chain. Shows: [control flow](/language/control-flow/), printing numbers and strings with the overloaded `io::println`.

```blom nocheck
for var i = 1; i <= 30; i += 1 {
    if i % 15 == 0 {
        io::println("FizzBuzz");
    } else if i % 3 == 0 {
        io::println("Fizz");
    ...
```

## mandelbrot.blom

Renders the Mandelbrot set as ASCII art, 72 columns by 28 rows. Shows: `f64` arithmetic, casts from integers with `as f64`, a function with an early `return` inside a loop.

```blom nocheck
fun escape_time(cr: f64, ci: f64, limit: i32) -> i32 {
    var zr = 0.0;
    var zi = 0.0;

    for var i = 0; i < limit; i += 1 {
        if zr * zr + zi * zi > 4.0 {
            return i;
        }

        val next = zr * zr - zi * zi + cr;
        zi = 2.0 * zr * zi + ci;
        zr = next;
    }

    return limit;
}
```

## primes.blom

The sieve of Eratosthenes up to 100, on a table of `bool`s allocated with `mem::zeroed`. Shows: [heap memory](/language/pointers/#heap-memory), returning a pointer from a function, pointer arithmetic.

```blom nocheck
fun sieve(limit: i64) -> bool* {
    val composite = mem::zeroed((limit + 1) as u64 * sizeof(bool)) as bool*;

    for var n: i64 = 2; n * n <= limit; n += 1 {
        if !*(composite + n) {
            for var multiple = n * n; multiple <= limit; multiple += n {
                *(composite + multiple) = true;
            }
        }
    }

    return composite;
}
```

## vectors.blom

A few particles bouncing around a box. Shows: [structs](/language/structs/) inside structs, a static constructor `Vec2::new`, methods taking `self` by value and by pointer, and `math::sqrt`.

```blom nocheck
fun Particle::update(self: Particle*, size: f64) {
    self.position = self.position.add(self.velocity);

    // bounce off the walls
    if self.position.x < 0.0 || self.position.x > size {
        self.velocity.x = -self.velocity.x;
    }
    if self.position.y < 0.0 || self.position.y > size {
        self.velocity.y = -self.velocity.y;
    }
}
```

## word_stats.blom

Counts the words and letters in a sentence and reports the longest word, building the report with a [`string::Builder`](/reference/std/string/#stringbuilder). Shows: walking through a string, character classes from `std/string`, unsigned counters.

## word_frequency.blom

Counts words with a generic [`Map<string, i64>`](/reference/std/collections/#map), then sorts a `List<WordCount>` by frequency and alphabetically. Shows: [generics](/language/generics/), the map `entry` helper, and ordering structs through a `compare` method.

## maze.blom

Finds the shortest route through a maze with breadth-first search, using a `Deque` as the queue and a `Map` to remember where each cell came from. The `Cell` key declares `Hashable` and implements `hash` and `equals`. Shows: [collections](/reference/std/collections/), [interfaces](/language/interfaces/) and custom hashing.

## game_of_life.blom

Conway's Game of Life on a 32×16 board that wraps around at the edges, seeded with a glider and some noise from a fixed-seed [`random::Random`](/reference/std/random/). By default it prints a few generations; with `--animate` it redraws the board in the terminal ten times a second:

```sh
blom run examples/game_of_life.blom --animate
```

Shows: a `Board` struct owning heap memory, many small methods, reading the command line, terminal escape codes (`\e[H\e[2J`), `io::flush` and `time::sleep_ms`.

```blom nocheck
fun Board::neighbours(self: Board*, x: i32, y: i32) -> i32 {
    var count = 0;
    for var dy = -1; dy <= 1; dy += 1 {
        for var dx = -1; dx <= 1; dx += 1 {
            if (dx != 0 || dy != 0) && self.get(x + dx, y + dy) {
                count += 1;
            }
        }
    }
    return count;
}
```

## More programs

The compiler's test programs in [`toolchain/tests/testdata/`](https://github.com/xhyrom/blom/tree/main/toolchain/tests/testdata) are small and focused, one feature each, with the expected output next to them in a `.out` file. The `error_*.blom` files show what the compiler's error messages look like.
