---
title: Operators
description: Arithmetic, comparison, logical and bitwise operators and their precedence.
---

## Arithmetic

| Operator | Meaning |
| --- | --- |
| `a + b`, `a - b`, `a * b`, `a / b` | add, subtract, multiply, divide |
| `a % b` | remainder |
| `-a` | negate |

Both operands must have the same type after [implicit widening](/language/types/#implicit-conversions): adding an `i32` to an `i64` gives an `i64`, adding an `i32` to an `f64` gives an `f64`. Integer division truncates toward zero. Integer overflow [wraps around](/language/types/#integer-arithmetic-wraps).

## Comparison

`==`, `!=`, `<`, `<=`, `>`, `>=` compare two numbers, characters, booleans or pointers and produce a `bool`. `==` and `!=` also compare the contents of two [strings](/language/strings/).

On structs, `==` and `!=` call `equals(self, other) -> bool`; ordering operators call `compare(self, other) -> i32` and compare its result with zero. Declare the corresponding built-in interfaces when appropriate. [Enums](/language/enums/) whose variants carry no data compare their variant automatically; enums carrying data need `equals` too. Arrays don't support comparison operators.

## Logical

| Operator | Meaning |
| --- | --- |
| `a && b`, `a and b` | true if both are true |
| <code>a &#124;&#124; b</code>, `a or b` | true if either is true |
| `!a` | not |

`and` and `or` are just other spellings of `&&` and `||`. The operands must be `bool`; Blom doesn't treat integers or pointers as truthy. Both operators short-circuit: the right side is evaluated only when needed.

```blom
import std/io;

fun check(result: bool, label: string) -> bool {
    io::println(label);
    return result;
}

fun @public main() {
    // prints only "a": the right side is skipped
    if check(false, "a") && check(true, "never") {
        io::println("unreachable");
    }

    val x = 5;
    if x > 1 and x < 10 or x == 42 {
        io::println("in range");
    }
}
```

## Bitwise

| Operator | Meaning |
| --- | --- |
| `a & b` | and |
| <code>a &#124; b</code> | or |
| `a ^ b` | exclusive or |
| `~a` | complement (flip all bits) |
| `a << n`, `a >> n` | shift left, shift right (arithmetic for signed types, logical for unsigned) |

All of them work on integers. Compound assignments exist for every arithmetic and bitwise operator: `+= -= *= /= %= &= |= ^= <<= >>=`.

## Other operators

| Operator | Meaning | See |
| --- | --- | --- |
| `&x`, `*p` | address of, dereference | [Pointers](/language/pointers/) |
| `x as T` | cast | [Types](/language/types/#casts-with-as) |
| `sizeof(T)` | size of a type in bytes, as a `u64` | [Pointers](/language/pointers/#sizeof) |
| `a[i]`, `a[i..j]` | indexing and slicing | [Strings](/language/strings/), [Arrays and slices](/language/arrays/) |
| `a..b` | half-open range, in `for` loops and slices | [Control flow](/language/control-flow/#for--in) |
| `a.b` | field access or method call | [Structs](/language/structs/) |
| `a::b` | module or type path | [Modules](/language/modules/) |
| `a name b` | infix call of an `@infix` function | [Functions](/language/functions/#infix-functions) |

## Precedence

From the loosest to the tightest binding. Operators on the same row are evaluated left to right, except assignment.

| Level | Operators |
| --- | --- |
| 1 | `=` and compound assignments (right to left) |
| 2 | <code>&#124;&#124;</code>, `or` |
| 3 | `&&`, `and` |
| 4 | <code>&#124;</code> |
| 5 | `^` |
| 6 | `&` |
| 7 | `==`, `!=` |
| 8 | `<`, `<=`, `>`, `>=` |
| 9 | infix function calls (`a max b`) |
| 10 | `<<`, `>>` |
| 11 | `+`, `-` |
| 12 | `*`, `/`, `%` |
| 13 | `as` |
| 14 | unary `-`, `!`, `~`, `&`, `*` |
| 15 | `.` and `::` |
| 16 | calls `f(x)`, indexing `a[i]` and parentheses |

Like in C, the bitwise operators bind looser than comparisons, so `a & 1 == 1` means `a & (1 == 1)` and fails to compile. Add parentheses: `(a & 1) == 1`.

```blom
import std/io;

fun @public main() {
    var x = 6;
    val p = &x;
    io::println(*p * 2);          // 12: dereference first
    io::println(-x * 2 + 1);      // -11
    io::println(~x & 0xff);       // 249
    io::println(1 + 2 << 3);      // 24: + before <<
    io::println(1 | 2 ^ 3 & 4);   // 3: & before ^ before |
    io::println((x & 1) == 0);    // true
    io::println(x as f64 / 4.0);  // 1.5: the cast applies to x only
}
```
