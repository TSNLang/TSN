# TSN Syntax and Core Conventions

> This document describes the target language design. The current v0.1
> compiler implements only a subset (see the root README and
> [status.md](status.md)); syntax such as classes, interfaces, `console.log`,
> `const`, `fN`/`uN` types and parameter modifiers is planned.
>
> The normative grammar is in [grammar.md](grammar.md). Runtime
> representations and builtins are in [runtime.md](runtime.md).

## Primitive types

| TSN type | Meaning |
| --- | --- |
| `i8`, `i16`, `i32`, `i64` | Signed integers |
| `u8`, `u16`, `u32`, `u64` | Unsigned integers |
| `f32`, `f64` | IEEE 754 floating point |
| `number` | Alias of `f64` (eases TS → TSN migration) |
| `bool` | Boolean |
| `string` | Immutable UTF-8 shared string handle (reference type) |
| `void` | No value (function/method return type only; there is no `()` type) |

`number` is deliberately an alias for `f64`, while the explicit `iN`/`uN`/`fN`
families remain available.

Other types:

- `T[]` — mutable shared growable array of `T` (reference type).
- `class` instances — shared reference-counted handles.
- `struct` values — inline value types.
- `Option<T>` — built-in optional value: `Some(x)` or `None` (no `null`).
- `Interface` / `Interface<Args...>` used as a type — trait object (dynamic
  dispatch), see [oop.md](oop.md#generics-and-dispatch).

## Bindings

- `let` is **mutable** — equivalent to Rust `let mut`.
- `const` is an **immutable binding** — the binding cannot be reassigned, moved
  out of, or passed as a `mut ref` argument (that would mutably borrow the
  binding slot). A non-reference `const` value is read-only as a whole: it
  cannot be mutably borrowed, reassigned, moved out of, or have its
  fields/indexes mutated.
- For reference-type values (`string`, arrays, class instances, trait-object
  handles and interface-typed object literal handles), `const` protects the
  binding, not the shared contents: property / index mutation and `mut` method
  calls on a `const` handle are allowed unless the target field/property is
  `readonly`. They do not rebind the handle. Such a handle itself may be passed
  as `value` or `ref`, but not as `mut ref` (that would borrow the binding
  slot); its mutable fields/indexes/properties may still be passed as `mut ref`
  because they are shared contents rather than the handle binding.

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

Parameters declare how ownership/borrowing is passed. Mode keywords appear only
in declarations; call sites do not repeat them.

| Syntax | Semantics | Rust equivalent |
| --- | --- | --- |
| `value: T` | Copy for Copy types; clone for non-Copy value types (requires `Clone`); for reference types this retains the handle (shallow, no `Clone` needed) | by-value `T: Clone` or handle copy |
| `mov value: T` | Move ownership into the callee; caller cannot use it afterwards | by-value move `T` |
| `ref value: T` | Immutable borrow | `&T` |
| `mut ref value: T` | Mutable borrow (only mutable borrow allows direct mutation) | `&mut T` |

- `value` and `mov` parameters are owned, mutable local bindings like `let`:
  assigning to one rebinds only that parameter, never the caller's place.
- A `ref` parameter is a read-only borrow: it cannot be assigned, moved out of,
  or used to mutate the borrowed place.
- A `mut ref` parameter is a mutable borrow of the caller's place. Assigning to
  the parameter writes a new value into the borrowed place (RHS is evaluated
  first, then the old value is dropped). Fields/indexes/properties can also be
  mutated through it. Example:
  `function increment(mut ref n: i32): void { n = n + 1; }` updates the
  caller's variable. The special receiver `this` is never assignable; a
  `mut ref this` receiver permits field/index/property mutation only.
- A `ref`/`mut ref` call argument must be a place expression (variable, field,
  index or property); literals and arbitrary temporaries cannot be borrowed.
  A `const` binding cannot be passed as `mut ref`.
- Parameters declared with `value: T` where `T` is a generic type parameter
  must satisfy the `Clone` requirement at each instantiation when `T` is a
  non-Copy value type (see [memory.md](memory.md#clone-and-deep-clone)).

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

| Syntax | Meaning | Rust equivalent |
| --- | --- | --- |
| `method(...)` | immutable receiver sugar | `&self` |
| `method(ref this, ...)` | immutable receiver | `&self` |
| `mut method(...)` | mutable receiver sugar | `&mut self` |
| `method(mut ref this, ...)` | mutable receiver | `&mut self` |
| `method(this, ...)` | move receiver | `self` |

Use sugar **or** explicit receiver syntax for a method declaration, never both
for the same method. Static methods are declared with `static` and called via
the type name (`Counter.reset()`); static and instance methods may share a
name.

## Declarations

- `function name<T>(params): Ret { ... }` — free function; generic parameters
  are inferred at call sites (no turbofish).
- `class Name<T> { fields; constructor(...); methods; static methods; }` —
  reference type, constructed with `new Name(...)`. A class with fields must
  declare a constructor; a fieldless class may omit it and gets an implicit
  public zero-argument constructor.
- `struct Name { fields; }` — inline value type; `copy struct` opts into Copy.
- `interface Name<T> extends Super { properties; methods; type Assoc; }` —
  contract, optionally with default methods; no state and no static members.
- `type Item = ConcreteType;` inside a class/struct binds an interface
  associated type.
- `Clone` is a built-in bound (`T: Clone`), not a user-declarable interface or
  trait-object type. See [memory.md](memory.md#clone-and-deep-clone).

## Object creation and member access

- Primary constructor uses TypeScript-style `new Type(...)`; generic classes
  take explicit type args `new Box<i32>(1)` (inferable ones may be omitted).
- Named factories are ordinary `static` methods called via the type name.
- Object literals `{ name: "Cũ" }` require a contextual `struct` or **pure-data
  interface** type (properties only; no required/default methods, no associated
  types, no supertraits). Classes are never constructed with literals (see
  [oop.md](oop.md#object-literals-and-typing)).
- TSN uses `.` for **all** member access: fields, methods, static factories,
  static/associated functions, and namespaced builtins. There is no `::`
  operator.
- Deep clone is `.clone()`; element access is `arr[i]`; array length is
  `arr.length` (read-only `u64`).

```tsn
console.log("Hello");

const user = new User("An", 20);
const copy = User.fromJson(json);
user.introduce();
let backup = user.clone();
```

## Output and builtins

`console.log(value)` is the standard printing builtin (TS-style naming; legacy
`println` in v0.1 is deprecated and removed by the alignment milestone in
[status.md](status.md)).

Overloads (exactly one argument, returns `void`):

- all signed/unsigned integers: decimal;
- `f32`/`f64`/`number`: decimal, shortest round-trip form; `NaN`, `inf`,
  `-inf`;
- `bool`: `true` / `false`;
- `string`: raw UTF-8 bytes.

Other types (arrays, classes, structs, interfaces, `Option`) are **not**
directly printable; print fields/elements explicitly. `console.log` always
appends `\n`. See [runtime.md](runtime.md#builtins).

```tsn
console.log("text");
console.log(42);
console.log(true);
console.log(3.14);
```

`panic(message: string)` aborts the program after printing the message to
stderr. It is used by runtime checks (bounds checks, allocation failure) and
may be called directly. There is no `null`.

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

- `if`/`while` conditions are parenthesized and must be `bool`.
- `else if` chains are allowed.
- Assignment is a statement (`x = expr;`), not a value expression. Postfix
  `++`/`--` and compound assignments `+=`, `-=`, `*=`, `/=`, `%=` are
  statements.
- Integer arithmetic wraps (two's complement); integer division/modulo by zero,
  signed division overflow, and array out-of-bounds abort at runtime.
- `%` is defined only for integers in v0.1; unary `-` is defined for signed
  integers and floats; unary `!` and `&&`/`||` require `bool`.
- Comments use `//` line comments and `/* ... */` block comments (not nested).
- Every statement ends with `;` except block statements and `if`/`while`.

See [grammar.md](grammar.md) for the complete EBNF.
