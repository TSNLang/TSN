# TSN Memory Safety

TSN targets memory safety without a garbage collector, following Rust's
ownership model while keeping TypeScript-like syntax. This document records the
decided model and the parts that are still open.

## Goals

- No GC pauses; deterministic destruction (RAII).
- No use-after-free, double-free, dangling references or data races in safe
  code.
- No `null`; absence is modeled explicitly (e.g. `Option<T>`, future).
- No uncontrolled shared mutable state.

## Bindings: `let` vs `const`

- `let` declares a **mutable binding** (equivalent to Rust `let mut`).
- `const` declares an **immutable binding**; reassigning it is a compile error.

```tsn
let x: i32 = 1;
x = 2; // OK

const y: i32 = 1;
y = 2; // ERROR
```

For reference-type values (objects, arrays, class instances), `const` protects
the binding, not the object contents:

```tsn
const user: User = { name: "Cũ" };
user = { name: "Khác" }; // ERROR: cannot reassign const binding
user.name = "Mới";       // OK: mutates the shared object
```

A `readonly` field cannot be mutated after construction.

## Ownership

- Every value has exactly one owner at a time.
- When the owner goes out of scope, the value is destroyed automatically
  (destructor / drop), releasing any resources it owns.
- Values are stored inline unless the type is a reference type (objects,
  arrays, class instances — see below).

## Parameter passing modes

Function and method parameters declare how a value is passed:

| Syntax             | Meaning                                                     | Rust equivalent       |
| ------------------ | ----------------------------------------------------------- | --------------------- |
| `value: T`         | Clone; callee gets an independent value (`T` must be Clone) | `T: Clone` by value   |
| `mov value: T`     | Move ownership; caller loses access afterwards              | `T` (move)            |
| `ref value: T`     | Immutable borrow                                            | `&T`                  |
| `mut ref value: T` | Mutable borrow                                              | `&mut T`              |

```tsn
function cloneArg(value: User): void { ... }
function takeOwnership(mov value: User): void { ... }
function readOnly(ref value: User): void { ... }
function update(mut ref value: User): void {
    value.name = "New";
}
```

> **TBD / tension:** for reference types (class/object/array), the
> object-semantics example shows a plain `value: User` parameter mutating the
> shared object (`mutateUser`). That aliases the caller's object, which does not
> match "clone gives an independent value" or "only `mut ref` allows mutation".
> The final rule for reference types must be specified (see open questions).

## Move vs Copy

- **Move by default** for non-Copy types: assigning or passing by value with
  `mov` transfers ownership. Using the moved-from variable afterwards is a
  compile error.
- **Copy types:** primitive types (`i8`/`i16`/`i32`/`i64`, `u8`/..., `f32`,
  `f64`, `bool`, ...) are copied instead of moved.
- **Clone:** explicit duplication for `value: T` parameters and explicit
  `.clone()` calls. Class/array/string types are move-only unless they support
  cloning.

## Borrowing

Borrowing uses `ref` (shared/immutable) and `mut ref` (mutable):

- Many shared `ref` borrows may coexist; they cannot mutate.
- At most one `mut ref` borrow may exist at a time, and no other borrows may
  overlap it.
- Borrows cannot outlive the owner: the compiler rejects dangling references.
- A borrow never changes ownership; destruction still happens at the owner's
  scope exit.

## Object / array / class instance references

Objects, arrays and class instances are **reference values** pointing to shared
storage:

- Mutating a property through one reference is visible through every reference
  to the same object ("vùng nhớ chung").
- Reassigning a variable or parameter only rebinds that local reference; other
  references keep pointing to the original object.
- `const` only prevents reassigning the binding; property mutation is still
  allowed (unless the field is `readonly`).

Decided example:

```tsn
interface User {
    name: string;
}

function mutateUser(u: User): void {
    u.name = "Mới"; // mutates shared object -> visible outside
}

function reassignUser(u: User): void {
    u = { name: "Khác" }; // only rebinds local reference -> outside unchanged
}

const user: User = { name: "Cũ" };

mutateUser(user);
console.log(user.name); // "Mới"

reassignUser(user);
console.log(user.name); // "Mới" (not "Khác")
```

This is TypeScript-like reference behavior, not Rust value semantics. How it is
reconciled with Rust-like aliasing/borrow safety is still an open design
question.

## RAII / destruction

- Destruction is deterministic: at the end of the owning scope, in reverse
  declaration order, and on early returns.
- Composite values drop their fields/elements.
- Move leaves the source uninitialized; its destructor does not run.

## Null safety

- Safe TSN has no `null`/`nil` value.
- Optional values use an explicit sum type (`Option<T>` / `T | null` to be
  decided) checked by the compiler.

## Unsafe / FFI

- FFI and raw pointers must be isolated in an explicit `unsafe` boundary; safe
  code cannot observe dangling pointers from it.

## Interaction with OOP

- A class definition is `struct + impl`: fields are data, methods are functions
  with `this`.
- A class instance is a reference value (shared storage, see above).
- Methods receive `this` by reference; mutating methods need a mutable receiver
  (exact syntax *TBD*).
- Composition (`this.engine.start()`) accesses fields through the instance
  reference.
- Interface values are represented as trait objects or monomorphized generics
  (implementation detail *TBD*).

## Rust mapping

| TSN concept                  | Rust equivalent                          |
| ---------------------------- | ---------------------------------------- |
| `let` mutable binding        | `let mut`                                |
| `const` binding              | `let` (immutable binding)                |
| owned value                  | `T`                                       |
| move                         | assignment/pass of non-Copy `T`          |
| Copy primitive               | `Copy` type                              |
| `value: T` (clone)           | by-value `T: Clone`                      |
| `mov value: T`               | by-value move `T`                        |
| shared borrow `ref`          | `&T`                                     |
| mutable borrow `mut ref`     | `&mut T`                                 |
| explicit duplication         | `Clone` / `.clone()`                     |
| automatic cleanup            | `Drop`                                   |
| absence of value             | `Option<T>`                              |
| interface object             | `&dyn Trait` / `Box<dyn Trait>`          |
| class instance reference     | shared reference type (exact Rust analog *TBD*) |

## Open questions

1. **Reference semantics vs borrow checker:** shared mutable references
   (TS-style) conflict with Rust's "no shared mutable state" rule. Decide
   whether class/object/array mutation requires `mut ref`, whether interior
   mutability is allowed, and how aliasing is checked.
2. **`value: T` for reference types:** shallow-copy the reference handle or
   deep-clone the object? What requires `Clone` (and is `Clone` automatic or
   explicit)?
3. **Method receivers:** syntax for immutable vs mutable receiver
   (`this` as `ref` vs `mut ref`), and whether fields can be mutated only in
   mutable methods.
4. **Lifetimes:** are lifetime annotations ever exposed, or fully inferred/
   elided? How are references stored in class fields?
5. **Copy opt-in syntax:** how does a class/struct declare Copy or Clone?
6. **Destructor syntax:** `drop()` method, `deinit`, or compiler-generated only
   for v0.1?
7. **Smart/shared pointers:** `Box<T>`, `Rc<T>`, `Arc<T>`, `RefCell<T>`
   equivalents and naming.
8. **Option / union syntax:** `Option<T>` vs `T | null`/`T?`.
9. **Strings and arrays:** owned `string` vs borrowed view; ownership/borrowing
   rules for arrays and slices.
10. **Concurrency:** Send/Sync-like markers are out of scope for v0.1.

## Non-goals for v0.1

- Borrow checker implementation (compiler still supports only primitives).
- GC, reference counting by default, manual `free`.
- Async/concurrency memory model.
