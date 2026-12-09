---
title: Deferred cleanup
description: Running cleanup code when a block ends with defer.
---

Blom has no garbage collector and no destructors, so memory and other resources are released by hand. `defer` keeps the release next to the acquisition: it schedules a call or a block to run when execution leaves the current block.

```blom
import std/io::{println};
import std/collections::List;

fun total(limit: i64) -> i64 {
    var numbers = List<i64>::new();
    defer numbers.free(); // runs however the function returns

    for i in 0..limit {
        numbers.push(i);
    }

    var sum: i64 = 0;
    for n in numbers {
        sum += n;
    }
    return sum;
}

fun @public main() {
    println(total(5)); // 10
}
```

## Forms

`defer` takes either a single call or a block:

```blom nocheck
defer list.free();
defer mem::free(buffer);
defer {
    io::println("closing");
    file.close();
}
```

Anything else, such as `defer 1 + 2;`, is an error: `defer body must be a function call or block`.

## When deferred code runs

Deferred actions belong to the **lexical block** they're written in, and run when that block is left, in reverse order (last deferred, first run):

```blom
import std/io::{println};

fun @public main() {
    defer println("outer");
    {
        defer println("inner 1");
        defer println("inner 2");
        println("inside");
    }
    println("after the block");
}
```

```text
inside
inner 2
inner 1
after the block
outer
```

- **Leaving early:** `return`, `break` and `continue` run the deferred actions of every block they leave, innermost first.
- **Loops:** a loop body is a new block on every iteration, so a `defer` inside it runs at the end of each iteration, including iterations ended by `continue` or `break`.
- **Branches:** a `defer` inside an `if` branch or a `match` arm only registers when that branch runs, and fires when the branch ends.

```blom
import std/io::{println};

fun @public main() {
    for i in 0..4 {
        defer println("end of {i}");
        if i == 1 {
            continue;
        }
        if i == 2 {
            break;
        }
        println("body {i}");
    }
}
```

```text
body 0
end of 0
end of 1
end of 2
```

## Evaluation happens at cleanup time

A deferred call and its arguments are evaluated when the cleanup runs, not when `defer` is reached. Deferred code sees the variables' latest values:

```blom
import std/io::{println};

fun @public main() {
    var count = 1;
    defer println("count is {count}"); // prints "count is 5"
    count = 5;
}
```

A returned value is computed and saved **before** cleanup runs, so a deferred block that changes a variable doesn't change what the function returns:

```blom
import std/io::{println};

fun value() -> i32 {
    var x = 1;
    defer {
        x = 2;
    }
    return x; // returns 1
}

fun @public main() {
    println(value()); // 1
}
```

This is what makes `return list.len();` after `defer list.free();` safe.

## Restrictions

Deferred code runs while the enclosing block is being left, so it can't redirect control flow:

- `return` inside a deferred body is an error,
- `break` or `continue` that would leave the deferred body is an error (loops entirely inside it are fine),
- `defer` can't be nested inside another deferred body.

Deferred actions don't run when the process ends abruptly: `process::exit`, `abort`, a failed bounds check or an `unwrap` on `None`.
