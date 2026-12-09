---
title: std/random
description: A small, seedable pseudo-random number generator.
---

```blom nocheck
import std/random;
```

A fast pseudo-random number generator (xorshift64*). The same seed always gives the same sequence, which is handy for tests and simulations. It is **not** suitable for cryptography.

## Example

```blom
import std/io;
import std/random;
import std/time;

fun @public main() {
    // seed from the clock for different numbers on every run
    var rng = random::Random::new(time::unix() as u64);

    val roll = rng.range(1, 7);           // 1 to 6
    io::println(roll);
    io::println(rng.float() < 1.0);       // true
    if rng.chance(0.5) {
        io::println("heads");
    } else {
        io::println("tails");
    }
}
```

## `random::Random`

```blom nocheck
struct Random {
    state: u64,
}
```

| Signature | Description |
| --- | --- |
| `fun Random::new(seed: u64) -> Random` | a generator seeded with `seed`; any seed works, including `0` |
| `fun Random::next(self: Random*) -> u64` | 64 random bits |
| `fun Random::range(self: Random*, low: i64, high: i64) -> i64` | a number in `low..high`: at least `low`, less than `high` |
| `fun Random::float(self: Random*) -> f64` | a number from `0.0` up to, but not including, `1.0` |
| `fun Random::chance(self: Random*, probability: f64) -> bool` | `true` with the given probability (`0.25` = one in four) |

The methods advance the generator's state, so the variable holding it must be a `var`.
