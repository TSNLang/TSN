# TSN Memory Safety

Status: **decided specification** for the target language. The v0.1 compiler
does not implement this model yet; see [status.md](status.md).

TSN targets memory safety without a garbage collector, following Rust's
ownership and borrow model while keeping TypeScript-like syntax. Reference
types (arrays, strings, class instances, trait objects and interface-typed
object literal handles) are **shared, reference-counted owning handles**
(Rc-like); value types are inline values.

## Goals

- No GC pauses; deterministic destruction (RAII).
- No use-after-free, double-free, dangling references or leaks from ordinary
  acyclic code in safe single-threaded code.
- No `null`; absence is modeled explicitly with `Option<T>`.
- Ownership, reference counting and borrowing are enforced or inserted by the
  compiler; safe code has no `free`.

## Type categories

| Category | Examples | Storage | Copy behavior |
| --- | --- | --- | --- |
| **Value type** | primitives (`bool`, `iN`, `uN`, `f32`, `f64`, `number`), `Option<T>`, structs, object literals with a `struct` contextual type | inline | Copy if primitive, `copy struct`, or `Option<T>` with Copy `T`; otherwise move (Clone only affects `value` parameters / `.clone()`) |
| **Reference type** | `string`, `T[]`, class instances, trait-object handles (interfaces used as values), object literals with a pure-data interface contextual type | heap allocation behind an owning handle | handle copy retains; `mov` moves the handle |

- Primitives are implicitly **Copy**. Assignment/passing copies the bits.
- A `struct` is a value type (inline). It is move-only unless declared
  `copy struct`, in which case all fields must be Copy and the struct cannot
  have a destructor.
- `string`, `T[]`, classes, interface trait objects and object literals with a
  pure-data interface contextual type are **reference types** and use the
  shared-handle model below.
- An object literal is not a type category by itself: its contextual type
  decides whether the result is an inline struct value or an interface
  reference handle. Classes are never created from object literals.
- `Option<T>` is a built-in inline owning value type. It is Copy when `T` is
  Copy, otherwise it moves by default; it is Clone when `T` is Clone (cloning
  clones the payload). Cloning an `Option<T>` whose payload is a reference
  handle clones the payload through `T`'s clone behavior (for `string`, a
  handle retain; for an array or class, a deep clone), not a bare shallow
  retain of the wrapper. Use `mov` or `ref` parameters to avoid cloning.
- Interfaces used as value types (trait objects) are owning shared handles
  (see [oop.md](oop.md#generics-and-dispatch)).

## Bindings: `let` vs `const`

- `let` declares a **mutable binding** (equivalent to Rust `let mut`).
- `const` declares an **immutable binding**. A `const` binding cannot be
  reassigned, moved out of, or passed as a `mut ref` argument (which would
  mutably borrow the binding slot). It may be read, copied (Copy values),
  cloned (Clone values), retained (reference handles) and shared-borrowed.
- A non-reference (value) `const` binding is read-only as a whole: mutable
  borrow, field/index mutation, assignment and move-out are forbidden. A
  reference handle stored in a field still refers to shared contents, but the
  handle field slot itself remains read-only.
- For reference-type values, `const` protects the binding, not the shared
  object contents: field/index/property mutation and `mut` receiver calls on a
  `const` handle are allowed because they do not rebind the handle. Mutation
  is still forbidden where the target field or property is `readonly`. The
  handle itself may be passed as `value` or `ref`, but not as `mut ref` (a
  mutable borrow of the handle binding); its mutable fields/indexes/properties
  may still be passed as `mut ref` because they are shared contents, not the
  handle binding. Mutable method calls are allowed because `this` is never
  assignable and the call mutates the shared object rather than rebinding the
  handle.

```tsn
let x: i32 = 1;
x = 2; // OK

const y: i32 = 1;
y = 2; // ERROR: cannot assign to const binding

const user: User = { name: "Cũ" };
user = { name: "Khác" }; // ERROR: cannot reassign const binding
user.name = "Mới";       // OK: mutates the shared object

const counter = new Counter();
counter.increment();     // OK: mutates shared object; does not rebind counter
```

## Reference types: reference-counted shared handles

**Decision:** every reference-type value is a non-null owning handle to a heap
allocation with a strong reference count (`Rc`-like).

- The compiler injects `retain` whenever a handle is copied.
- The compiler injects `release` when a live handle is destroyed or overwritten.
  A moved-from slot is not released and must not be used again.
- When the strong count reaches zero, the allocation's destructor runs and its
  memory is freed immediately.
- There is no tracing GC, no cycle collector, and no manual `free` in safe code.

Consequences:

1. **Who frees and when:** the last owning handle to an allocation. Destruction
   happens deterministically at the point where that last handle dies (scope
   exit, reassignment, return value moved out, or `release` after a temporary).
2. **Multiple handles alias the same allocation** and all see each other's
   mutations. This is the deliberate TypeScript-like behavior of TSN.
3. **Aliasing is memory-safe** because every live handle keeps the allocation
   alive; there are no dangling reference-type handles.
4. **Cycles are not collected.** A cycle of reference handles leaks unless
   broken explicitly (e.g. overwriting a field with `None`) or using weak
   handles. `weak<T>` is planned for a later version and is not part of v0.1;
   safe code must not rely on cycles being freed.
5. Reference counts are **non-atomic** and reference-type handles are not
   shareable across threads. Multi-threaded safe code, `Arc` and locks are out
   of scope for v0.1.
6. Allocation failure aborts the program through the runtime panic handler.

### Aliasing details

```tsn
interface User {
    name: string;
}

function mutateUser(u: User): void {
    u.name = "Mới"; // mutates shared object -> visible outside
}

function reassignUser(u: User): void {
    u = { name: "Khác" }; // only rebinds local handle -> outside unchanged
}

const user: User = { name: "Cũ" };
mutateUser(user);          // handle copied (retained) at call
console.log(user.name);    // "Mới"
reassignUser(user);
console.log(user.name);    // "Mới" (not "Khác")
```

- Reassigning a handle only rebinds that variable/field; other handles keep
  pointing to the original allocation.
- Passing a reference type to `value: T` copies (retains) the handle (shallow).
  Deep copying requires `.clone()`.
- Passing to `mov value: T` moves the handle without changing the reference
  count; the caller's variable becomes invalid.
- `const` protects the binding; `readonly` protects a field.

## Copy, move, clone, parameter modes

| Form | Copy value type | Non-Copy value type | Reference handle |
| --- | --- | --- | --- |
| `let b = a;` / `b = a;` | copy | move (source invalid) | retain handle (alias) |
| `value: T` parameter | copy | implicit `.clone()` (requires Clone) | retain handle (alias) |
| `mov value: T` parameter | move | move | move (no refcount change) |
| `ref value: T` parameter | borrow | borrow | borrow the handle/place |
| `mut ref value: T` parameter | mutable borrow | mutable borrow | mutable borrow of the handle/place |
| `return a;` | copy | move out | retain or move-out (compiler may elide) |

Call sites do not repeat the mode keyword: the compiler takes the mode from the
callee signature.

- **Move by default** applies to non-Copy **value** types. Using a moved-from
  variable, field or element is a compile error; its destructor does not run.
- **Handles are shared-copyable**: copying a handle is always a cheap `retain`.
  Use `mov` to transfer a handle without the refcount round-trip.
- **Explicit deep clone:** `.clone()` (see below).

### `Copy` opt-in

- Primitives are implicitly Copy.
- User value types opt in with `copy struct Name { ... }`. Every field must be
  Copy; a Copy type may not have reference-type fields or a custom destructor.
  `readonly` fields are allowed and copied.
- Classes, strings, arrays, trait objects and interface object-literal handles
  are never Copy in the value sense. Struct literals and `copy struct` values
  are inline values and Copy when the struct is `copy struct`. Reference
  handles are always shared-copyable (retain), which is different from
  duplicating the contents.

### Clone and deep clone

- `Clone` is a built-in capability bound (`T: Clone`), not a user-declarable
  interface, not a value type, and not usable as a trait object.
- `Clone` is satisfied by:
  - primitives and `copy struct` types (clone = copy);
  - `string` (clone = handle retain; no buffer copy is observable);
  - `T[]` when `T` is Clone (new array with each element deep-cloned);
  - `Option<T>` when `T` is Clone;
  - a class/struct that declares a custom `clone(): Self` method (immutable
    receiver), or whose fields are all Clone (the compiler synthesizes a deep
    clone).
- Trait objects (interfaces used as values) are **not Clone** in v0.1. Clone a
  concrete value before coercing it to an interface, or clone fields explicitly.
- `.clone()` is the single explicit deep-clone syntax and is valid only on
  Clone types. For class and array allocations it allocates a new allocation
  with recursively cloned contents and reference count 1; `string.clone()` is
  a handle retain (no buffer copy is observable); `Option<T>.clone()` clones
  its payload; primitives and `copy struct` values copy. Trait objects are not
  Clone in v0.1.
- A custom `clone(): Self` overrides the synthesized deep clone. `clone` is a
  reserved method name: the only allowed declaration has the immutable receiver
  contract `ref this` (written `clone(): Self` or explicitly
  `clone(ref this): Self`), no parameters, return type `Self`, and no
  visibility, generic or static modifiers; it cannot be declared in an
  interface. The synthesized clone copies fields directly (including
  private/readonly fields) and does **not** run the constructor.
- A struct clone copies fields (deep-cloning reference-type fields).
- If a type contains a field that is not Clone and has no custom clone, deriving
  clone is a compile error.

```tsn
class User {
    name: string;

    constructor(name: string) {
        this.name = name;
    }
}

let a = new User("An");
let b = a;            // alias: same object, refcount 2
let c = a.clone();    // deep clone: independent object, refcount 1
b.name = "Bình";
console.log(a.name);  // "Bình"
console.log(c.name);  // "An"
```

## Parameter passing modes

| Syntax | Meaning | Rust equivalent |
| --- | --- | --- |
| `value: T` | Copy for Copy values; clone for non-Copy value types; reference types retain the handle (shallow) | `T: Clone` for values; handle copy for refs |
| `mov value: T` | Move ownership into the callee; caller loses access | by-value move `T` |
| `ref value: T` | Immutable borrow | `&T` |
| `mut ref value: T` | Mutable borrow | `&mut T` |

- `value: T` for a non-Copy value type requires `T` to be Clone; the compiler
  calls `.clone()` at the call site.
- `value: T` for a reference type retains the handle; the callee and caller
  share the allocation. No `Clone` requirement is imposed for reference handles.
- For a generic `T`, the `value: T` requirement is checked at each
  instantiation: `T` must be Copy, a reference handle, or Clone. An explicit
  `T: Clone` bound guarantees the requirement inside generic declarations.
- `value` and `mov` parameters are owned, mutable local bindings like `let`:
  assigning to one rebinds only that local parameter, never the caller's place.
- A `ref` parameter is a read-only borrow: it cannot be assigned, moved out
  of, or used to mutate the borrowed place.
- A `mut ref` parameter is a mutable borrow of the caller's place. Assigning
  to the parameter writes a new value into the borrowed place: the RHS is
  evaluated first, then the old value is dropped, then the new value is
  stored. Fields/indexes/properties can also be mutated through it. This is
  how `function increment(mut ref n: i32): void { n = n + 1; }` updates the
  caller's variable and how `function replace(mut ref u: User): void { u =
  new User("New"); }` rebinds a mutable caller handle. For a reference handle,
  assigning to the `mut ref` parameter replaces the caller's handle slot and
  releases the old handle; other aliases to the old object are unaffected.
- `this` is never assignable. A `mut ref this` receiver permits mutation of
  fields/indexes/properties, but `this = ...` is always a compile error; method
  calls on a `const` reference handle are allowed because they cannot rebind
  the caller's handle.
- Arguments to `ref`/`mut ref` parameters must be place expressions (variable,
  field, index or property); literals and arbitrary temporaries cannot be
  borrowed. A `const` binding itself cannot be passed as `mut ref`; an owned
  `let` binding can. A mutable field/index/property reached through a `const`
  reference handle may be passed as `mut ref` because that borrows the shared
  contents, not the `const` binding.
- Mode keywords appear only in declarations; call sites are unannotated.

## Borrowing

Borrowing uses `ref` (shared/immutable) and `mut ref` (mutable):

- Many shared `ref` borrows of the same place may coexist.
- At most one `mut ref` borrow of a place may exist at a time; no other borrow
  (shared or mutable) of that place may overlap it.
- While a place is shared-borrowed: it cannot be moved, reassigned, mutably
  borrowed, or modified through that path.
- While a place is mutably borrowed: it cannot be read, copied, moved,
  reassigned, or borrowed through any other path.
- Borrows cannot outlive the owning place; the compiler rejects dangling
  references.
- A borrow never changes ownership and never changes the reference count.
- Destruction still happens when the owning handle dies, not when a borrow
  ends.
- Borrows end at their **last use** (non-lexical lifetimes). An implementation
  may conservatively extend a borrow to the end of its block only if it accepts
  a subset of this specification.
- A `const` binding itself cannot be passed as a `mut ref` argument, and a
  non-reference `const` value cannot be mutably borrowed in any way. A
  reference-type `const` handle may be mutably accessed through the handle
  (field/index/property mutation, mutable borrowing of those shared fields, and
  `mut` receiver calls) because that mutates the shared object without
  rebinding the binding; the binding itself still cannot be assigned or moved.
  Mutable receiver calls are allowed because a receiver is not an assignable
  place (`this` is never assignable).

### Borrows and aliasing handles

The borrow checker tracks **places** (variables, fields, elements), not heap
allocations. Because multiple owned handles may alias the same allocation:

- A loan `ref x` / `mut ref x` restricts only the borrowed place `x` (and its
  reachable fields through `x`).
- Another independently owned handle `y` that aliases the same allocation may
  still read or mutate the shared object. `ref` is therefore **not** a global
  freeze of the allocation, and `mut ref` is not global exclusivity.
- This is a deliberate deviation from Rust's aliasing guarantees. Memory safety
  is preserved by reference counting, and data races are excluded because safe
  TSN v0.1 is single-threaded and handles are not threadsafe.
- Mutating a field through a `ref` borrow is always a compile error, even if no
  other borrow exists. Use `mut ref`.

### Lifetimes

- Lifetimes are **fully inferred**; there is no lifetime annotation syntax
  (`'a`) in TSN.
- Borrowed return types are written `ref T` / `mut ref T`. Elision rules:
  1. For an instance method with a borrowed receiver (`ref this` or
     `mut ref this`), a borrowed return is tied to the receiver borrow.
  2. For a free function, a static method, or an instance method with a move
     receiver and exactly one borrowed non-receiver parameter, a borrowed
     return is tied to that parameter.
  3. Otherwise a borrowed return is a compile error (no explicit escape hatch
     in v0.1).
- Borrowed return values are temporary: they cannot be stored in a variable,
  field, array element, or returned again in a way that outlives their source.
  They may be used immediately (passed onward as a borrow, read, have methods
  called on them, or have an owned Copy field/property copied out).

### References in fields and collections

- `ref`/`mut ref` **cannot be stored in class/struct fields, array elements, or
  interface properties**. Fields hold owned values or owned reference handles.
- There are no reference-typed local variables; `ref`/`mut ref` appear in
  parameter lists, method receivers and borrowed return types.
- Sharing an object across fields is done by storing an owned reference handle
  (retained automatically), not by storing a borrow.

### `readonly`

- `readonly` is a static, declaration-level property of a field or interface
  property. It is checked on every access through every alias, owned handle,
  borrow, or interface.
- A `readonly` field/property may be assigned only during construction of that
  value: `this.field = ...` in the declaring class's own constructor, or as a
  field initializer in a struct/object literal. It cannot be assigned on
  another instance. After construction it can never be assigned, even through
  `mut ref this`, a `const` reference handle, or a mutable handle.
- Mutating a non-readonly field of an object pointed to by a `readonly` field
  is allowed: `readonly` freezes the field slot, not the transitive object
  graph. Use `readonly` on every field of a frozen object to freeze deeply.
- Interfaces may declare `readonly` properties; implementing fields must match
  the readonly modifier. A writable interface property requires a writable
  field and a vtable setter slot; a `readonly` property has only a getter slot.
- Writing a non-readonly interface property requires a mutable access path: an
  owned handle binding (including a `const` reference handle, because it does
  not rebind the handle) or a `mut ref` borrow. A `ref` borrow cannot write a
  property.
- There is no interior mutability in safe TSN v0.1.

## RAII / destruction

- Destruction is deterministic.
- Locals are dropped in reverse declaration order at scope exit, on early
  `return`, and on `break`/`continue` (if added later).
- Function parameters are dropped after locals, in reverse parameter order.
- Class/struct fields are dropped in declaration order.
- Array elements are dropped in index order `0..len`.
- Assigning over a live value drops the old value after evaluating the RHS.
- A moved-from value is not dropped.
- For reference handles, dropping means `release`; the destructor runs only
  when the strong count reaches zero.
- Composite values drop their fields/elements as part of their own drop.

### Destructor syntax

```tsn
class File {
    private fd: i32;

    constructor(fd: i32) {
        this.fd = fd;
    }

    drop(mut ref this): void {
        // release OS resource
    }
}
```

- A destructor is declared as a special method `drop(mut ref this): void`.
  Receiver sugar (`mut drop()`) is not allowed for `drop`.
- It is called automatically at most once, when the last strong handle is
  released (or when a value-type instance is dropped). Explicit calls are a
  compile error.
- Inside `drop`, `this` is still valid; the destructor must not let `this`
  escape (no retaining/copying the handle out, no storing it anywhere).
  After `drop`, fields are dropped and memory is freed.
- A type may have at most one `drop`; `drop` cannot be generic or static.
- `copy struct` cannot declare `drop`.
- Panicking in `drop` aborts the program (TSN has no unwinding).
- If no custom `drop` is declared, the compiler emits the default recursive
  drop of fields/elements.

## Object / array / class instance references

Decided model: objects, arrays, strings, class instances, interface trait-object
handles and interface-typed object literals are reference types — shared,
reference-counted owning handles. Object literals with a `struct` contextual
type are inline values, not reference handles.

- Mutating a property through one handle is visible through every handle to the
  same object.
- Reassigning a handle only rebinds that handle.
- Passing with plain `value: T` retains (copies) the handle.
- `mov value: T` moves the handle; the caller cannot use it afterwards.
- `ref value: T` borrows read-only; `mut ref value: T` borrows mutably.
- `const` only prevents reassigning the binding; property/index mutation and
  mutable-receiver calls are allowed through a `const` handle unless the target
  field/property is `readonly`.
- Trait objects are not Clone in v0.1; concrete classes/structs may be Clone
  (see [Clone and deep clone](#clone-and-deep-clone)).

## Null safety

- Safe TSN has no `null`/`nil` value and no null literal.
- Absence is modeled with the built-in generic `Option<T>`:
  - `Some(value)` constructs a present value.
  - `None` constructs an absent value (its type argument is inferred from
    context).
  - v0.1 supports construction, passing, storing, cloning when `T` is Clone,
    and `==`/`!=` when `T` supports equality; pattern matching/destructuring is
    deferred (compiler support tracked in [status.md](status.md)).
- `Option<T>` is an owning inline value: when it holds a reference handle,
  dropping the Option releases it. It is Copy when `T` is Copy, move-only
  otherwise by default, and Clone when `T` is Clone (see
  [Type categories](#type-categories) and
  [Clone and deep clone](#clone-and-deep-clone)).

## Unsafe / FFI

- FFI and raw pointers must be isolated in an explicit `unsafe` boundary; safe
  code cannot observe dangling pointers from it.
- `unsafe` syntax is not part of v0.1 and is specified later.

## Concurrency

- Safe TSN v0.1 is single-threaded.
- Reference counts are non-atomic; reference handles cannot cross thread
  boundaries.
- `Send`/`Sync`-like markers, `Arc<T>` and synchronization primitives are
  future work and must not be assumed by code written today.

## Rust mapping

| TSN concept | Rust equivalent |
| --- | --- |
| `let` mutable binding | `let mut` |
| `const` binding | `let` (immutable binding) |
| `value: T` parameter (Copy) | `T: Copy` |
| `value: T` parameter (non-Copy value) | `T: Clone` |
| `mov value: T` | by-value move `T` |
| shared borrow `ref` | `&T` (place-scoped, not allocation-scoped) |
| mutable borrow `mut ref` | `&mut T` (place-scoped) |
| reference-type handle | `Rc<T>` (non-atomic, shared handle) |
| class/array mutation through alias | `Rc<RefCell<T>>` behavior, but statically unchecked across independent handles |
| explicit duplication | `.clone()` |
| automatic cleanup | `Drop` / `drop(mut ref this)` |
| absence of value | `Option<T>` |
| interface value type | `Rc<dyn Trait>` fat handle (see [oop.md](oop.md#generics-and-dispatch)) |
| method receiver `ref this` | `&self` |
| method receiver `mut ref this` | `&mut self` |
| method receiver `this` | `self` (moves the handle) |
| `copy struct` | `#[derive(Copy)] struct` |
| `weak<T>` | `Weak<T>` (planned, not v0.1) |

## Deferred (not blocking v0.1 implementation)

1. `weak<T>` / cycle breaking API and syntax.
2. Interior mutability (`Cell`/`RefCell` equivalents) and multi-threaded shared
   ownership (`Arc`, `Send`/`Sync`).
3. `unsafe` / raw pointer / FFI syntax.
4. Pattern matching and destructuring for `Option<T>`.
5. Reference lifetimes beyond the elision rules above (no explicit lifetime
   annotations are planned for v0.1).
6. Dynamic cloning of trait objects (`.clone()` on interface handles); clone a
   concrete value before coercing it to an interface in v0.1.

## Non-goals for v0.1

- Garbage collection, cycle collector, manual `free`.
- Borrow checker in the current compiler snapshot (it is part of the target
  language and the alignment plan in [status.md](status.md)).
- Async/concurrency memory model.
