---
title: Enums and match
description: Tagged values with per-variant data and exhaustive pattern matching.
---

An enum is a value that can be one of several variants. Each variant may carry its own data.

## Declaring and constructing enums

```blom
import std/io::{println};

enum Shape {
    Circle(f64),
    Rect(f64, f64),
    Empty,
}

fun @public main() {
    val shapes = [Shape::Circle(1.0), Shape::Rect(2.0, 3.0), Shape::Empty];
    println(shapes.len()); // 3
}
```

Build a variant with its type and name. Unit variants use the name alone; variants with fields look like function calls. Variant names are checked, including their field count and field types.

Enums can have methods, `@public` visibility, interfaces and generic parameters:

```blom nocheck
enum @public Tree<T> {
    Leaf(T),
    Node(Tree<T>*, Tree<T>*),
}
```

A recursive enum stores a pointer, just like a recursive struct. Inside an enum, `None` is conventionally declared before `Some` if a zero-initialized value should mean "no value": a zeroed enum is its first variant with zeroed fields.

Enums whose variants all hold no data support `==` and `!=` automatically:

```blom nocheck
enum Direction { North, East, South, West }

val north = Direction::North;
println(north == Direction::North); // true
```

For enums carrying data, define `equals` if you need equality.

## Matching variants

`match` selects the first arm whose pattern fits:

```blom
import std/io::{println};

enum Shape {
    Circle(f64),
    Rect(f64, f64),
    Empty,
}

fun Shape::area(self: Shape) -> f64 {
    return match self {
        Circle(r) => 3.0 * r * r,
        Rect(w, h) => w * h,
        Empty => 0.0,
    };
}

fun @public main() {
    println(Shape::Circle(2.0).area()); // 12
    println(Shape::Empty.area());       // 0
}
```

A variant pattern binds the fields by name. `_` ignores one field or, as a complete pattern, any value. A lowercase name that is not a unit variant binds the whole value.

Patterns can be nested:

```blom nocheck
match value {
    Some(Some(x)) => println(x),
    Some(None) => println("empty inner option"),
    None => println("nothing"),
}
```

Use a block for multiple statements or an early return. Like any [block expression](/language/control-flow/#block-expressions), a block arm produces its last expression when it has no semicolon:

```blom nocheck
val found = match first_even(values) {
    Some(v) => {
        val doubled = v * 2;
        doubled
    }
    None => {
        println("missing");
        return;
    }
};
```

An arm that ends with `return`, `break` or `continue` doesn't count toward the match's type.

## Literals, alternatives and guards

Numbers, characters, strings and booleans can be matched by literal:

```blom
import std/io::{println};

fun @public main() {
    for number in 0..5 {
        val label = match number {
            0 => "zero",
            1 | 2 | 3 => "few",
            other if other > 4 => "many",
            _ => "some",
        };
        println(label);
    }
}
```

`|` tries several patterns in one arm. Alternatives cannot bind names, because different alternatives would not provide the same variables.

`if` adds a guard after the pattern. The guard must be `bool` and runs only after the pattern fits.

## Exhaustiveness

The compiler checks that the arms handle every value. If not, it names a concrete missing case:

```text
Error: This match doesn't handle Some(Some(_))
Hint: Add Some(Some(_)) => ..., or _ => ... for the rest
```

Only an unguarded catch-all makes a match on an open-ended type such as `i32` exhaustive. Guards do not count as unconditional coverage because they can fail. Enum variants and the two boolean values are tracked individually, including nested fields, so `Key(c, true)` and `Key(c, false)` together cover `Key(_, _)`.

## Match as an expression

When every arm produces a value, `match` is an expression:

```blom nocheck
val area = match shape {
    Circle(r) => 3.14 * r * r,
    Rect(w, h) => w * h,
    Empty => 0.0,
};
```

The arm results must be compatible. As a statement, `match` needs no trailing semicolon; the semicolon above ends the variable declaration instead.

## Generic enums and type inference

Generic enum constructors infer arguments from fields where possible:

```blom nocheck
val leaf = Tree<i32>::Leaf(4);
val some = Some(5); // Option<i32> through the prelude
```

The context can supply arguments that a constructor cannot determine:

```blom nocheck
var missing: Option<i64> = None;
return Err("failed");

fun half(n: i32) -> Option<i32> {
    if n % 2 == 0 {
        return Some(n / 2);
    }
    return None;
}
```

With no such context, write them out or declare the variable's type:

```blom fails nocheck
var missing = None;
```

The prelude provides `Option` and `Result`; see [Option and Result](/reference/std/option-result/) for their methods and examples. Their constructors `Some`, `None`, `Ok` and `Err` can be used without an enum prefix. Local names still take precedence over prelude imports.
