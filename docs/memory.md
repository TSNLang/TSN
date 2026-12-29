# TSN Memory Safety

TSN targets memory safety without a garbage collector, following Rust's
ownership model while keeping TypeScript-like syntax. This document records the
model and the parts that are still open.

## Goals

- No GC pauses; deterministic destruction (RAII).
- No use-after-free, double-free, dangling references or data races in safe
  code.
- No `null`; absence is modeled explicitly (e.g. `Option<T>`, future).
- No implicit shared mutable state.

## Core model (decided)

### Ownership

- Every value has exactly one owner at a time.
- When the owner goes out of scope, the value is destroyed automatically
  (destructor / drop), releasing any resources it owns.
- Values are stored inline unless explicitly placed behind a pointer/reference
  type.

### Move vs Copy

- **Move by default:** assigning a value or passing it by value transfers
  ownership. Using the moved-from variable afterwards is a compile error.
- **Copy types:** primitive types (`i8`/`i16`/`i32`/`i64`, `u8`, `bool`, ...)
  are copied instead of moved. Small `struct`/`class` types may opt into Copy
  only if all their fields are Copy.
- **Clone:** deep/explicit duplication is opt-in (explicit `.clone()` or
  equivalent), never implicit for move-only types such as `string`, arrays or
  classes with owned resources.

### Borrowing

- A borrow lets code use a value without taking ownership.
- Two forms, as in Rust:
  - shared borrow (`&T`): many simultaneous shared borrows; read-only.
  - mutable borrow (`&mut T`): exactly one mutable borrow, and no other
    borrows at the same time.
- Borrows cannot outlive the owner: the compiler rejects dangling references.
- A borrow never changes ownership; destruction still happens at the owner's
  scope exit.

### RAII / destruction

- Destruction is deterministic: at the end of the owning scope, in reverse
  declaration order, and on early returns.
- Composite values (classes, arrays, structs) drop their fields/elements.
- Move leaves the source uninitialized; its destructor does not run.

### Null safety

- Safe TSN has no `null`/`nil` value.
- Optional values use an explicit sum type (`Option<T>` / `T | null` to be
  decided) checked by the compiler.

### Unsafe / FFI

- FFI (`@ffi.lib` in the legacy design) and raw pointers must be isolated in an
  explicit `unsafe` boundary; safe code cannot observe dangling pointers from
  it.

## Interaction with OOP

Since a class is `struct + impl`:

- A class field owns its value; constructing an instance moves arguments into
  its fields.
- A method receives `this` by reference (shared or mutable borrow, see the
  open question about receiver syntax), so calling a method does not consume
  the instance.
- An interface value stored as a trait object borrows or owns its underlying
  value according to the reference/ownership type used (`&dyn`, boxed, ...).
- Composition (`this.engine.start()`) borrows the owned field; no hidden
  aliasing and no shared mutable state.

## Rust mapping

| TSN concept              | Rust equivalent                         |
| ------------------------ | --------------------------------------- |
| owned value              | `T`                                     |
| move                     | assignment/pass of non-Copy `T`         |
| Copy primitive           | `Copy` type                             |
| shared borrow            | `&T`                                    |
| mutable borrow           | `&mut T`                                |
| explicit duplication     | `Clone` / `.clone()`                    |
| automatic cleanup        | `Drop`                                  |
| absence of value         | `Option<T>`                             |
| interface object         | `&dyn Trait` / `Box<dyn Trait>`         |

## Open questions (syntax and details)

The semantic model above is fixed; the surface syntax is not.

1. **Borrow syntax:** are `&` / `&mut` explicit in TSN source, or does the
   compiler infer borrowing automatically at call sites ("automatic borrowing")
   while keeping safety? Inference can keep TypeScript-like ergonomics, but the
   rules must be precisely specified.
2. **Lifetimes:** are lifetime annotations ever exposed to users, or fully
   inferred/elided? How are references stored in class fields?
3. **Mutability:** are `let` bindings immutable by default (Rust-like) with a
   `mut` keyword, or mutable by default like TypeScript? Does `let mut` exist,
   or is mutability tied to the borrow form?
4. **Copy opt-in syntax:** how does a class/struct declare Copy or Clone?
   (`copy class`, derive attribute, ...)
5. **Destructor syntax:** `drop()` method, `deinit`, or compiler-generated only
   for v0.1?
6. **Smart/shared pointers:** `Box<T>`, `Rc<T>`, `Arc<T>`, `RefCell<T>`
   equivalents — needed in stdlib later; syntax/names not defined.
7. **Option / union syntax:** `Option<T>` generic enum vs `T | null`/`T?`.
8. **Strings:** is `string` an owned UTF-8 buffer (Rust `String`) with distinct
   borrowed `str` views? How does string concatenation allocate?
9. **Arrays/slices:** ownership and borrowing rules for arrays/views.
10. **Concurrency:** Send/Sync-like markers are out of scope for v0.1.

## Non-goals for v0.1

- Borrow checker implementation (compiler still supports only primitives).
- GC, reference counting by default, manual `free`.
- Async/concurrency memory model.
