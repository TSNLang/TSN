# TSN Memory Safety

TSN targets memory safety without a garbage collector, following Rust's
ownership and borrow model while keeping TypeScript-like syntax and reference
semantics for objects. This document records the decided model and the parts
that are still open.

## Goals

- No GC pauses; deterministic destruction (RAII).
- No use-after-free, double-free, dangling references or data races in safe
  code.
- No `null`; absence is modeled explicitly (e.g. `Option<T>`, future).
- Ownership/borrowing enforced by the compiler.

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
- Value types are stored inline. Reference types (objects, arrays, class
  instances) are handles to shared storage.

## Parameter passing modes

Function and method parameters declare how a value is passed:

| Syntax             | Meaning                                                     | Rust equivalent       |
| ------------------ | ----------------------------------------------------------- | --------------------- |
| `value: T`         | Copy/clone value; for reference types copies the handle (shallow) | `T: Clone` by value |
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

Details:

- For **value types** (primitives, structs), `value: T` produces an
  independent copy/clone; non-Copy types must be cloneable.
- For **reference types** (objects, arrays, class instances), `value: T` copies
  the reference handle (shallow copy). Both handles point to the same object
  and see each other's field mutations. Deep cloning is explicit.
- `mov value: T` transfers ownership of the value/handle; the caller's variable
  cannot be used afterwards.
- `ref value: T` is a read-only borrow; `mut ref value: T` is the only borrow
  that permits mutation through the borrow.

## Move vs Copy

- **Move by default** for non-Copy types: assigning or passing with `mov`
  transfers ownership. Using the moved-from variable afterwards is a compile
  error.
- **Copy types:** primitive types (`i8`/`i16`/`i32`/`i64`, `u8`/..., `f32`,
  `f64`, `bool`, ...) are copied instead of moved.
- **Clone:** duplication for `value: T` parameters and explicit clone
  operations. String/class/array are move-only unless they support cloning.

## Borrowing

Borrowing uses `ref` (shared/immutable) and `mut ref` (mutable):

- Many shared `ref` borrows may coexist; they cannot mutate.
- At most one `mut ref` borrow may exist at a time, and no other borrows may
  overlap it.
- Borrows cannot outlive the owner: the compiler rejects dangling references.
- A borrow never changes ownership; destruction still happens at the owner's
  scope exit.

## Object / array / class instance references

Decided model (option A): objects, arrays and class instances are **reference
types** — shared mutable handles to a heap allocation, like TypeScript.

- Mutating a property through one reference is visible through every reference
  to the same object.
- Reassigning a variable or parameter only rebinds that local reference; other
  references keep pointing to the original object.
- Passing with plain `value: T` copies the reference handle (shallow copy), so
  the callee mutates the same object (see `mutateUser` below).
- `mov value: T` moves ownership of the handle; caller cannot use its variable
  afterwards.
- `ref value: T` gives read-only access through that borrow;
  `mut ref value: T` allows mutation through that borrow.
- `const` only prevents reassigning the binding; property mutation is still
  allowed (unless the field is `readonly`).

Decided example (object-literal typing itself remains TBD — see
[oop.md](oop.md#open-questions)):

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

> **Note:** because multiple owned handles may alias the same object, field
> mutation through owned handles is allowed by design (TypeScript-like). The
> borrow checker guards explicit `ref`/`mut ref` borrows, moves and lifetimes;
> aliasing between owned handles is a deliberate feature, with residual safety
> details (concurrency, interior mutability) tracked as open questions.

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
- **Method receivers** follow borrow semantics (see
  [oop.md](oop.md#methods-and-receivers)):
  - `method(ref this, ...)` / sugar `method(...)` — immutable borrow (`&self`)
  - `method(mut ref this, ...)` / sugar `mut method(...)` — mutable borrow
    (`&mut self`); required to mutate fields
  - `method(this, ...)` — moves the instance (`self`); caller cannot use it
    afterwards
- Composition (`this.engine.start()`) accesses fields through the instance
  reference.
- Interface method receiver contracts must match the implementing method's
  receiver mode (immutable/mutable/move).

## Rust mapping

| TSN concept                     | Rust equivalent                          |
| ------------------------------- | ---------------------------------------- |
| `let` mutable binding           | `let mut`                                |
| `const` binding                 | `let` (immutable binding)                |
| owned value                     | `T`                                      |
| move (`mov`)                    | assignment/pass of non-Copy `T`          |
| Copy primitive                  | `Copy` type                              |
| `value: T` (value types)        | by-value `T: Clone`                      |
| `value: T` (reference types)    | shallow handle copy                      |
| `mov value: T`                  | by-value move `T`                        |
| shared borrow `ref`             | `&T`                                     |
| mutable borrow `mut ref`        | `&mut T`                                 |
| explicit duplication            | `Clone` / `.clone()`                     |
| automatic cleanup               | `Drop`                                   |
| absence of value                | `Option<T>`                              |
| interface object                | `&dyn Trait` / `Box<dyn Trait>`          |
| method receiver `ref this`      | `&self`                                  |
| method receiver `mut ref this`  | `&mut self`                              |
| method receiver `this`          | `self`                                   |
| class instance reference        | shared reference type (exact Rust analog *TBD*) |

## Open questions

1. **Aliasing of reference handles:** multiple owned handles may alias the same
   object and mutate it (decided). Remaining details: whether `ref`/`mut ref`
   borrow rules can be fully checked when handles escape/cross function
   boundaries, and how interior mutability is exposed (future).
2. **Deep clone syntax:** explicit `.clone()` or another operation for
   reference types; when is deep cloning required/allowed?
3. **Destructor syntax:** `drop()` method, `deinit`, or compiler-generated only
   for v0.1? When does a shared object get destroyed — last handle / owner?
   (reference counting vs single ownership needs specification).
4. **Lifetimes:** are lifetime annotations ever exposed, or fully inferred/
   elided? How are references stored in class fields?
5. **Copy/Clone opt-in syntax:** how does a class/struct declare Copy or Clone?
6. **Smart/shared pointers:** `Box<T>`, `Rc<T>`, `Arc<T>`, `RefCell<T>`
   equivalents and naming.
7. **Option / union syntax:** `Option<T>` vs `T | null`/`T?`.
8. **Strings and arrays:** owned `string` vs borrowed view; ownership/borrowing
   rules for arrays and slices.
9. **Method receiver edge cases:** default receiver for interface default
   methods, `this` move with fields, and receiver variance in supertraits.
10. **Concurrency:** Send/Sync-like markers are out of scope for v0.1.

## Non-goals for v0.1

- Borrow checker implementation (compiler still supports only primitives).
- GC, reference counting by default, manual `free`.
- Async/concurrency memory model.
