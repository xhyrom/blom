---
title: std/time
description: Monotonic clocks, wall-clock time and sleeping.
---

```blom nocheck
import std/time;
```

Clocks and sleeping.

## Example

```blom
import std/io;
import std/time;

fun @public main() {
    val start = time::now_ns();
    time::sleep_ms(100);
    val elapsed = (time::now_ns() - start) / 1_000_000;

    io::println("slept for about {elapsed} ms");
    val now = time::unix();
    io::println("seconds since 1970: {now}");
}
```

## Functions

| Signature | Description |
| --- | --- |
| `fun now_ns() -> i64` | a monotonic timestamp in nanoseconds |
| `fun now_ms() -> i64` | a monotonic timestamp in milliseconds |
| `fun unix() -> i64` | the wall-clock time in seconds since 1 January 1970 (UTC) |
| `fun sleep_ms(milliseconds: i64)` | calls `nanosleep` once; a signal can interrupt the sleep early |

The monotonic clock never jumps backwards, even when the system time is changed, so use `now_ns` or `now_ms` to measure durations: take the difference of two readings. Their absolute value has no meaning. Use `unix` for the current date and time.
