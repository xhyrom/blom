---
title: std/string
description: String methods, character classes, C string conversion and string::Builder.
---

```blom nocheck
import std/string;
```

Helpers for working with [strings](/language/strings/): methods on `string`, character classification, conversion to and from C strings, and a growable `string::Builder`. The basics, `.len()`, indexing, slicing and `==`, are built into the language and need no import.

## Example

```blom new
import std/io;
import std/string;

fun @public main() {
    val line = "  width = 640  ";
    val trimmed = line.trim();

    if trimmed.starts_with("width") && trimmed.contains("=") {
        val start = trimmed.find("=") + 1;
        var value: i64 = 0;
        if trimmed[start..].parse_i64(&value) {
            io::println("width is {value}");       // width is 640
        }
    }

    var report = string::Builder::new();
    report.push("upper: ");
    for c in "blom" {
        report.push_char(string::to_upper(c));
    }
    io::println(report.as_string());               // upper: BLOM
    report.free();
}
```

## String methods

Call these on any `string`, for example `text.trim()`. None of them allocate.

| Signature | Description |
| --- | --- |
| `fun string::starts_with(self: string, prefix: string) -> bool` | whether the text begins with `prefix` |
| `fun string::ends_with(self: string, suffix: string) -> bool` | whether the text ends with `suffix` |
| `fun string::contains(self: string, needle: string) -> bool` | whether `needle` occurs anywhere in the text |
| `fun string::find(self: string, needle: string) -> i64` | the byte position of the first `needle`, or `-1` |
| `fun string::trim(self: string) -> string` | the text without leading and trailing whitespace, as a view |
| `fun string::count(self: string, c: char) -> i64` | how many times `c` occurs |
| `fun string::parse_i64(self: string, result: i64*) -> bool` | parses an optionally signed base 10 integer (surrounding whitespace allowed) into `result`; `false` if the text isn't a number |
| `fun string::split(self: string, separator: string) -> Splitter` | walks the pieces between separators, see below |

### Splitting

`split` returns a `string::Splitter`; each call to `next` writes the next piece (a view) and returns `false` when there are none left. Empty pieces are kept.

```blom new
import std/io;
import std/string;

fun @public main() {
    var parts = "a,bb,,c".split(",");
    var part = "";
    while parts.next(&part) {
        io::print("<{part}>");      // <a><bb><><c>
    }
    io::println();
}
```

## Comparing

`==` and `!=` compare contents and are built in. For ordering:

| Signature | Description |
| --- | --- |
| `fun compare(a: string, b: string) -> i32` | negative when `a` sorts before `b`, zero when equal, positive otherwise (byte order) |

## Characters

Classification and case conversion for ASCII characters:

| Signature | Description |
| --- | --- |
| `fun is_digit(c: char) -> bool` | `'0'` to `'9'` |
| `fun is_alpha(c: char) -> bool` | `'a'` to `'z'` and `'A'` to `'Z'` |
| `fun is_space(c: char) -> bool` | space, tab, newline or carriage return |
| `fun to_upper(c: char) -> char` | the uppercase letter, or `c` unchanged |
| `fun to_lower(c: char) -> char` | the lowercase letter, or `c` unchanged |

## Owned strings and C strings

| Signature | Description |
| --- | --- |
| `fun copy(text: string) -> string` | a heap copy of `text`; also how to keep an [interpolated string](/language/strings/#interpolated-strings-are-temporary) |
| `fun free(text: string)` | frees a string from `copy` or `Builder::to_string` |
| `fun to_cstr(text: string) -> cstr` | a NUL-terminated heap copy for C; free it with `mem::free` |
| `fun from_cstr(text: cstr) -> string` | a view of a C string's bytes, without copying |

## `string::Builder`

A Builder collects text in a heap buffer that grows as needed. Declare it with `var`, since its methods change it, and free it when you're done.

| Signature | Description |
| --- | --- |
| `fun Builder::new() -> Builder` | an empty builder |
| `fun Builder::with_capacity(capacity: i64) -> Builder` | an empty builder with room for `capacity` bytes |
| `fun Builder::push(self: Builder*, text: string)` | appends text; interpolated strings work too: `b.push("{x},")` |
| `fun Builder::push_char(self: Builder*, c: char)` | appends one byte |
| `fun Builder::push_i64(self: Builder*, value: i64)` | appends a number in decimal |
| `fun Builder::push_f64(self: Builder*, value: f64)` | appends a number in `%g` style |
| `fun Builder::reserve(self: Builder*, extra: i64)` | makes room for at least `extra` more bytes |
| `fun Builder::len(self: Builder*) -> i64` | the number of bytes so far |
| `fun Builder::clear(self: Builder*)` | empties the builder, keeping its buffer |
| `fun Builder::as_string(self: Builder*) -> string` | the contents as a view, valid until the builder changes |
| `fun Builder::to_string(self: Builder*) -> string` | an independent heap copy of the contents; free it with `string::free` |
| `fun Builder::free(self: Builder*)` | frees the buffer |
