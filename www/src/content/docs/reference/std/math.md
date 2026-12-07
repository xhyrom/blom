---
title: std/math
description: Numeric helpers, limits and the C math library.
---

```blom nocheck
import std/math;
```

Numeric helpers. Functions that work on one specific type are also methods: `math::abs(x)` and `x.abs()` are the same thing.

## Example

```blom
import std/io;
import std/math;

fun @public main() {
    io::println(math::gcd(12, 18));        // 6
    io::println(math::lcm(4, 6));          // 12
    io::println((-5).abs());               // 5
    io::println(42.clamp(0, 10));          // 10
    io::println(math::ipow(2, 10));        // 1024
    io::println(math::is_prime(97));       // true
    io::println(math::sqrt(2.0));          // 1.41421
    io::println(math::i64::max());         // 9223372036854775807
}
```

## Absolute value, minimum, maximum, clamp

`abs`, `min` and `max` come as methods on `i32`, `i64` and `f64`, and as free functions with overloads for the same three types. `clamp` is a method only.

| Signature | Description |
| --- | --- |
| `fun i32::abs(self: i32) -> i32` (also `i64`, `f64`) | absolute value: `x.abs()` |
| `fun abs(x: i32) -> i32` (also `i64`, `f64`) | absolute value: `math::abs(x)` |
| `fun i32::min(self: i32, other: i32) -> i32` (also `i64`, `f64`) | the smaller of two values: `a.min(b)` |
| `fun i32::max(self: i32, other: i32) -> i32` (also `i64`, `f64`) | the larger of two values: `a.max(b)` |
| `fun min(a: i32, b: i32) -> i32` (also `i64`, `f64`) | the smaller of two values |
| `fun max(a: i32, b: i32) -> i32` (also `i64`, `f64`) | the larger of two values |
| `fun i32::clamp(self: i32, low: i32, high: i32) -> i32` (also `i64`, `f64`) | `self` limited to the range `low..=high` |

The absolute value of the most negative integer wraps to itself, as in C.

## Integer functions

| Signature | Description |
| --- | --- |
| `fun ipow(base: i64, exponent: i64) -> i64` | `base` raised to a non-negative integer power, by squaring |
| `fun fact(n: i64) -> i64` | factorial `n!`; `-1` for negative `n`. Overflows (wraps) above `20!` |
| `fun gcd(a: i64, b: i64) -> i64` | greatest common divisor; the result can wrap negative when its magnitude doesn't fit in `i64` |
| `fun lcm(a: i64, b: i64) -> i64` | least common multiple; `0` if either is `0` |
| `fun is_prime(n: i64) -> bool` | primality by trial division |

## Limits

Static functions on the integer types:

| Signature | Value |
| --- | --- |
| `fun i64::max() -> i64` | 9223372036854775807 |
| `fun i64::min() -> i64` | -9223372036854775808 |
| `fun i32::max() -> i32` | 2147483647 |
| `fun i32::min() -> i32` | -2147483648 |
| `fun u64::max() -> u64` | 18446744073709551615 |
| `fun u32::max() -> u32` | 4294967295 |

Call them with the module prefix: `math::i32::max()`.

## Constants

| Signature | Value |
| --- | --- |
| `fun pi() -> f64` | 3.141592653589793 |
| `fun e() -> f64` | 2.718281828459045 |

## C math library

These are C's `libm` functions, declared `@native`. Angles are in radians.

| Signature | Description |
| --- | --- |
| `fun sqrt(x: f64) -> f64` | square root |
| `fun pow(base: f64, exponent: f64) -> f64` | `base` to the power `exponent` |
| `fun sin(x: f64) -> f64`, `cos`, `tan` | trigonometric functions |
| `fun atan2(y: f64, x: f64) -> f64` | angle of the point `(x, y)` |
| `fun floor(x: f64) -> f64`, `ceil`, `round` | rounding to whole numbers |
| `fun log(x: f64) -> f64` | natural logarithm |
| `fun exp(x: f64) -> f64` | `e` to the power `x` |
