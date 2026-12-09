---
title: Strings
description: String values, length, indexing, slicing, comparison, interpolation, building strings and cstr.
---

A `string` is a piece of UTF-8 text. Under the hood it's two values, a pointer to the bytes and their length, so getting the length is instant and a string can point into the middle of another one without copying.

```blom
import std/io;

fun @public main() {
    val name = "Blom";
    val size = name.len();
    io::println("{name} has {size} letters"); // Blom has 4 letters
}
```

String literals live in the program's read-only data and are valid for the whole run.

## Length and indexing

`text.len()` is the number of **bytes**, as an `i64`. `text[i]` is the byte at position `i`, as a `char`. Indexing is bounds-checked: reading past the end stops the program with a message like `index 5 out of bounds for length 3`.

```blom
import std/io;

fun @public main() {
    val word = "level";
    val last = word.len() - 1;
    val half = word.len() / 2;
    var palindrome = true;
    for i in 0..half {
        if word[i] != word[last - i] {
            palindrome = false;
        }
    }
    io::println(palindrome); // true
}
```

Strings are immutable: `text[0] = 'X';` is an error. To make modified text, build a new string with a [`string::Builder`](#building-strings).

Because strings are UTF-8, a character outside ASCII takes more than one byte: `"kůň".len()` is 5, not 3, and indexing gives you single bytes.

## Looping over a string

`for c in text` visits every byte as a `char`; `for i, c in text` also gives its position:

```blom
import std/io;
import std/string;

fun @public main() {
    val text = "Blom 2026";
    var digits = 0;
    for c in text {
        if string::is_digit(c) {
            digits += 1;
        }
    }
    io::println("{digits} digits"); // 4 digits
}
```

## Slicing

`text[a..b]` is the part of `text` from byte `a` up to, but not including, byte `b`. Either end can be left out: `text[a..]` runs to the end, `text[..b]` starts at the beginning, and `text[..]` is the whole string.

```blom
import std/io;

fun @public main() {
    val path = "std/string.blom";
    io::println(path[..3]);    // std
    io::println(path[4..10]);  // string
    io::println(path[11..]);   // blom
}
```

A slice is a view: it shares the bytes of the original string and copies nothing. The bounds are checked like indexes.

## Comparing

`==` and `!=` compare the contents of two strings, so two strings with the same bytes are equal wherever they are stored:

```blom
import std/io;

fun @public main() {
    val command = "build --release";
    if command[..5] == "build" {
        io::println("building");
    }
}
```

All six comparison operators work on strings. Ordering is lexicographic by bytes; when one string is a prefix of another, the shorter string sorts first. Equality compares contents, not pointers. [`std/string`](/reference/std/string/) also has `starts_with`, `ends_with`, `contains` and `find`.

## Interpolation

A string literal can contain expressions in braces. Each `{expression}` is evaluated and formatted into the text: variables, fields, calls and arithmetic all work.

```blom
import std/io;

fun @public main() {
    val user = "ada";
    val tries = 3;
    val ratio = 0.756;
    val ok = true;
    io::println("{user} logged in after {tries} tries ({ok})");
    // ada logged in after 3 tries (true)
    io::println("success rate: {ratio:.2}");
    // success rate: 0.76
    io::println("next try: {tries + 1}"); // next try: 4
}
```

Numbers, `bool`, `char` and strings can all be interpolated. Interpolation is the usual way to print values in Blom.

### Format specs

After the expression, a `:` and a short spec controls how the value is written. The specs follow C's `printf`:

| Spec | Example | Result |
| --- | --- | --- |
| `.N` | `"{ratio:.2}"` with `ratio = 0.756` | `0.76`: `N` digits after the point |
| `N` | `"[{tries:5}]"` with `tries = 3` | `[    3]`: right-aligned in `N` columns |
| `-N` | `"[{user:-8}]"` with `user = "ada"` | `[ada     ]`: left-aligned in `N` columns |
| `x` | `"{mask:x}"` with `mask = 255` | `ff`: hexadecimal |
| `o` | `"{mode:o}"` with `mode = 420` | `644`: octal |
| `e` | `"{big:e}"` with `big = 1500.0` | `1.500000e+03`: scientific notation |

To write a literal brace, double it: `"{{x}}"` is the text `{x}`.

### Interpolated strings are temporary

An interpolated string is built in a temporary heap buffer. The compiler allocates it on the spot and automatically frees it after the call it's passed to. It can therefore only be used directly as a function argument, as in `io::println("n = {n}")` or `builder.push("{key}={value}")`. Storing it in a variable is an error. To keep the text beyond the call, copy it to the heap with `string::copy`; you own that copy and free it when you're done:

```blom
import std/io;
import std/string;

fun @public main() {
    val n = 42;
    val message = string::copy("the answer is {n}");
    io::println(message);
    string::free(message);
}
```

## Building strings

There's no `+` for strings because durable joining needs persistent storage. Use a `string::Builder`, which grows a heap buffer as needed and makes its ownership explicit. The short-lived temporary allocated by interpolation above is the one automatic exception:

```blom
import std/io;
import std/string;

fun @public main() {
    var line = string::Builder::new();
    for i in 1..6 {
        line.push("{i}");
        if i < 5 {
            line.push_char(',');
        }
    }
    io::println(line.as_string()); // 1,2,3,4,5
    line.free();
}
```

`as_string()` is a view of the builder's buffer that is valid until the builder changes; `to_string()` returns an independent heap copy that you free with `string::free`. The full API is in the [`std/string` reference](/reference/std/string/).

## Strings and C

C functions don't take a `string`; they take a `cstr`, a pointer to NUL-terminated bytes. A string **literal** converts to `cstr` automatically, so calls like `printf("hello\n")` just work. A `string` variable doesn't, because its bytes aren't followed by a NUL in general (think of a slice in the middle of a longer string). Convert explicitly:

- `string::to_cstr(text)` copies `text` into a new NUL-terminated heap buffer, which you free with `mem::free` when C is done with it.
- `string::from_cstr(c)` turns a C string into a `string` that views the same bytes, measuring its length once.

See [Calling C](/language/calling-c/) for the details.

## Ownership in short

| Where the string comes from | Who frees it |
| --- | --- |
| a literal | nobody, it lives for the whole program |
| a slice of another string | nobody, it's a view; it's valid as long as the original is |
| `string::copy(...)`, `builder.to_string()` | you, with `string::free` |
| `builder.as_string()` | the builder; free the builder with `builder.free()` |
| `string::from_cstr(c)` | whoever owns `c` |
