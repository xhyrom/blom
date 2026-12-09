---
title: Option and Result
description: Optional values and recoverable failures from Blom's prelude.
---

`Option<T>` represents a value that may be absent. `Result<T, E>` represents either a successful value or an error.

Both are generic enums in the standard library. The [prelude](/language/modules/#the-prelude) imports them and their constructors into every module, so none of these names needs an explicit import.

## Option

```blom
import std/io::{println};

fun find_age(name: string) -> Option<i64> {
    if name == "ada" {
        return Some(36);
    }
    return None;
}

fun @public main() {
    match find_age("ada") {
        Some(age) => println("ada is {age}"),
        None => println("unknown"),
    }

    println(find_age("grace").unwrap_or(0)); // 0
}
```

`Option<T>` has two variants:

```blom nocheck
enum Option<T> {
    None,
    Some(T),
}
```

### Methods

| Method | Behavior |
| --- | --- |
| `is_some() -> bool` | whether the option is `Some` |
| `is_none() -> bool` | whether the option is `None` |
| `unwrap() -> T` | returns the value; aborts for `None` |
| `expect(message: string) -> T` | returns the value; aborts with your message for `None` |
| `unwrap_or(fallback: T) -> T` | returns the value or the supplied fallback |

Use `match` when the missing case needs its own logic. `unwrap` and `expect` are for cases where absence is a programming error, not for ordinary error handling.

`None` is declared first, so a zero-initialized `Option<T>` is `None`:

```blom nocheck
var selected: Option<string>;
println(selected.is_none()); // true
```

## Result

```blom
import std/io::{println};
import std/string;

fun parse_age(text: string) -> Result<i64, string> {
    var age: i64 = 0;
    if !text.parse_i64(&age) {
        return Err("not a number");
    }
    return Ok(age);
}

fun @public main() {
    match parse_age("36") {
        Ok(age) => println("age: {age}"),
        Err(message) => println("error: {message}"),
    }

    println(parse_age("unknown").unwrap_or(0)); // 0
}
```

`Result<T, E>` has separate types for its success value and error:

```blom nocheck
enum Result<T, E> {
    Ok(T),
    Err(E),
}
```

### Methods

| Method | Behavior |
| --- | --- |
| `is_ok() -> bool` | whether the result is `Ok` |
| `is_err() -> bool` | whether the result is `Err` |
| `unwrap() -> T` | returns the success value; aborts for `Err` |
| `unwrap_or(fallback: T) -> T` | returns the success value or the fallback |
| `ok() -> Option<T>` | turns `Ok` into `Some` and discards an `Err` |
| `err() -> Option<E>` | turns `Err` into `Some` and discards an `Ok` |

Prefer matching or propagating a `Result` in application code. There are no exceptions and no automatic `?` operator; the control flow stays visible.

## Type inference and prelude names

A constructor can get type arguments from its destination:

```blom nocheck
var nothing: Option<i64> = None;
var failure: Result<i64, string> = Err("bad input");

fun missing() -> Option<i64> {
    return None;
}
```

Without enough context, the compiler asks for an explicit type:

```blom fails nocheck
var nothing = None;
```

`std/prelude` publicly re-exports `std/option` and `std/result`. A local declaration with the same name takes precedence over a prelude name.
