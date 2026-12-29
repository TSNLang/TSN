# TSN Syntax and Core Conventions

> This document describes the target language design. The current v0.1
> compiler implements only a subset (see the root README); syntax such as
> classes, interfaces, `console.log`, `fN`/`uN` types and parameter modifiers
> is planned.

## Primitive types

| TSN type        | Meaning                                              |
| --------------- | ---------------------------------------------------- |
| `i8`, `i16`, `i32`, `i64` | Signed integers                           |
| `u8`, `u16`, `u32`, `u64` | Unsigned integers                         |
| `f32`, `f64`              | Floating point                            |
| `number`                  | Alias of `f64` (eases TS → TSN migration) |
| `bool`                    | Boolean                                   |
| `string`                  | Owned string                              |
| `void`                    | No value                                  |

`number` is deliberately an alias for `f64`, while the explicit `iN`/`uN`/`fN`
families remain available.

## Bindings

- `let` is **mutable** — equivalent to Rust `let mut`.
- `const` is **immutable** — the binding cannot be reassigned.

```tsn
let count: i32 = 0;
count = count + 1; // OK

const limit: i32 = 10;
limit = 20; // ERROR: cannot reassign const
```

For object / array / class instances, `const` protects the binding, not the
contents: mutating a property is allowed unless the property is `readonly`.
See [memory.md](memory.md#object--array--class-instance-references).

## Parameter passing modes

Parameters declare how ownership/borrowing is passed:

| Syntax             | Semantics                                                        | Rust equivalent              |
| ------------------ | ---------------------------------------------------------------- | ---------------------------- |
| `value: T`         | Pass by clone; callee receives an independent value; `T` must be Clone | by-value `T: Clone`     |
| `mov value: T`     | Move ownership into the callee; caller cannot use it afterwards  | by-value move `T`            |
| `ref value: T`     | Immutable borrow                                                | `&T`                         |
| `mut ref value: T` | Mutable borrow (only mutable borrow allows direct mutation)     | `&mut T`                     |

Examples:

```tsn
function inspect(ref user: User): void {
    console.log(user.name);
}

function rename(mut ref user: User): void {
    user.name = "New";
}

function consume(mov user: User): void {
    // `user` is owned here and dropped at the end of the function
}
```

Methods use the same parameter modes for ordinary parameters. The receiver
`this` has its own forms (see [oop.md](oop.md#methods-and-receivers)):

| Syntax                     | Meaning                | Rust equivalent |
| -------------------------- | ---------------------- | --------------- |
| `method(...)`              | immutable receiver sugar | `&self`       |
| `method(ref this, ...)`    | immutable receiver     | `&self`         |
| `mut method(...)`          | mutable receiver sugar | `&mut self`     |
| `method(mut ref this, ...)` | mutable receiver      | `&mut self`     |
| `method(this, ...)`        | move receiver          | `self`          |

Use sugar **or** explicit receiver syntax for a method declaration, never both
for the same method. Static methods are declared with `static` and called via
the type name (`Counter.reset()`); static and instance methods may share a
name.

## Object creation and member access

- Primary constructor uses TypeScript-style `new Type(...)`.
- Named factories are ordinary `static` methods called via the type name.
- TSN uses `.` for **all** member access: fields, methods, static factories,
  static/associated functions, and namespaced builtins. There is no `::`
  operator.

```tsn
console.log("Hello");

const user = new User("An", 20);
const copy = User.fromJson(json);
user.introduce();
```

## Output

`console.log(value)` is the standard printing builtin (TS-style naming; legacy
`print(...)` in old examples is replaced by `console.log(...)`).

```tsn
console.log("text");
console.log(42);
console.log(true);
```

## Functions, control flow

```tsn
function add(a: i32, b: i32): i32 {
    return a + b;
}

function main(): i32 {
    let x = add(1, 2);
    if (x > 2) {
        console.log(x);
    } else {
        console.log(0);
    }
    while (x < 5) {
        x = x + 1;
    }
    return 0;
}
```

Comments use `//` line comments and `/* ... */` block comments.
