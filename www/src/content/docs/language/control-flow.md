---
title: Control flow
description: if and else, if and block expressions, loops over ranges and iterators, break and continue.
---

Conditions are written without parentheses and must be of type `bool`. The body is always a block in braces.

## if and else

```blom
import std/io;

fun @public main() {
    for var i = 1; i <= 15; i += 1 {
        if i % 15 == 0 {
            io::println("FizzBuzz");
        } else if i % 3 == 0 {
            io::println("Fizz");
        } else if i % 5 == 0 {
            io::println("Buzz");
        } else {
            io::println(i);
        }
    }
}
```

An integer isn't a condition by itself: write `if count != 0`, not `if count`.

## if expressions

`if` can also produce a value. Each branch's value is its **last expression without a semicolon**:

```blom
import std/io;

fun classify(n: i32) -> string {
    return if n < 0 { "negative" } else if n == 0 { "zero" } else { "positive" };
}

fun @public main() {
    val n = 7;
    val parity = if n % 2 == 0 { "even" } else { "odd" };
    io::println(parity);          // odd
    io::println(classify(-3));    // negative
    io::println(10 + if n > 5 { 1 } else { 0 }); // 11
}
```

An `if` expression works anywhere a value does: in `val`/`var`, assignments, arguments, arithmetic and `return`. The rules:

- A value-producing `if` needs an `else`: `val x = if c { 1 };` is an error.
- The branches must have compatible types, with the same conversions as [`match` arms](/language/enums/#match-as-an-expression): numbers widen, and `Some(1)` in one branch with `None` in the other gives an `Option<i32>`.
- A branch that leaves with `return`, `break` or `continue` doesn't count toward the type: `val x = if ok { value } else { return; };`.
- A branch ending in `value;` (with a semicolon) produces nothing, so it can't be mixed with a branch that does.

Without a value, `if` is an ordinary statement and `else` stays optional.

## Block expressions

Any block produces a value the same way, so a standalone block can compute a value with its own local helpers:

```blom
import std/io;

fun @public main() {
    val answer = {
        val base = 40;
        base + 2
    };
    io::println(answer); // 42
}
```

A block whose last statement ends with `;`, an empty block, or a block ending in a statement is `void`. A `match` arm written as a block yields its last expression too.

Function bodies are the exception: there is **no implicit return**. A function's final `compute()` without a semicolon is an `Expected semicolon` error; write `return compute();`.

## while

`while` repeats its body as long as the condition is true:

```blom
import std/io;

fun @public main() {
    // the Collatz sequence of 6
    var n = 6;
    while n != 1 {
        io::print(n);
        io::print(" ");
        if n % 2 == 0 {
            n /= 2;
        } else {
            n = 3 * n + 1;
        }
    }
    io::println(n);
}
```

## for

`for` has two forms. The full one has an initializer, a condition and a step, separated by semicolons:

```blom
import std/io;

fun @public main() {
    for var i = 0; i < 5; i += 1 {
        io::print(i);
    }
    io::println();
}
```

The variable declared in the initializer is local to the loop. The second form leaves out the initializer and uses an existing variable, which keeps its value after the loop:

```blom
import std/io;

fun @public main() {
    var i = 0;
    for i < 5; i += 2 {
        io::print(i);
    }
    io::println();
    io::println(i); // 6
}
```

For a loop with only a condition, use `while`.

## for ... in

`for name in sequence` runs the body once for each element of a range, a string, an array or a slice. `in` is a keyword.

A range `a..b` counts from `a` up to, but not including, `b`:

```blom
import std/io;

fun @public main() {
    for i in 0..5 {
        io::print(i);       // 01234
    }
    io::println();
}
```

A string yields its bytes as `char`s, and an [array or slice](/language/arrays/) yields its elements:

```blom
import std/io;

fun @public main() {
    var vowels = 0;
    for c in "interpolation" {
        if c == 'a' || c == 'e' || c == 'i' || c == 'o' || c == 'u' {
            vowels += 1;
        }
    }
    io::println("{vowels} vowels"); // 6 vowels

    val primes = [2, 3, 5, 7, 11];
    var sum = 0;
    for p in primes {
        sum += p;
    }
    io::println("sum = {sum}");     // sum = 28
}
```

With two names, the first one is the position (an `i64`, starting at 0) and the second the element:

```blom
import std/io;

fun @public main() {
    val names = ["ada", "grace", "linus"];
    for i, name in names {
        io::println("{i}: {name}");
    }
}
```

The loop variables are new variables local to the loop; assigning to them doesn't change the sequence. To change array elements, index the array: `for i, x in values { values[i] = x * 2; }`.

### Custom iterators

Any type with suitable `iter()` and `next()` methods can be used in `for ... in`. `iter()` returns a fresh iterator; `next` fills its second argument and reports whether an element was produced:

```blom nocheck
fun List<T>::iter(self: List<T>*) -> ListIterator<T> {
    // ...
}

fun ListIterator<T>::next(self: ListIterator<T>*, item: T*) -> bool {
    // write the next element to *item, then return true;
    // return false at the end
}
```

The standard [collections](/reference/std/collections/) implement this protocol. A type can provide `next` directly instead of separate `iter()` and iterator types. The two-name `for i, value in ...` form works here too: `i` is an `i64` starting at 0 and increases once per iteration.

## break and continue

`break` leaves the innermost loop, `continue` skips to its next iteration (in a three-part `for` loop, the step still runs). Both work in every kind of loop, including `for ... in`. Using either outside a loop is a compile error.

```blom
import std/io;

fun @public main() {
    for var i = 0; i < 100; i += 1 {
        if i % 2 == 0 {
            continue;
        }
        if i > 9 {
            break;
        }
        io::print(i);
        io::print(" ");
    }
    io::println(); // 1 3 5 7 9
}
```

`while true { ... }` with a `break` inside works as an endless loop with an exit.

## Struct literals in conditions

A struct literal right after `if`, `while` or `for` would be confused with the start of the body, so wrap it in parentheses: `if (Point { x: 1, y: 2 }).is_origin() { ... }`.

## Returning early

`return` leaves the function from anywhere, including from inside loops. A function that returns a value must return one on every path; the compiler checks this:

```blom fails
fun pick(a: bool) -> i32 {
    if a {
        return 1;
    }
    // Error: Function 'pick' must return a value of type 'i32' on every path
}

fun @public main() {
    pick(true);
}
```
