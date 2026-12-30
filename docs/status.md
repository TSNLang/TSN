# Compiler Status and Documentation Alignment

Status: **decided policy**. The documents in `docs/` are the normative target
language. The current v0.1 compiler is an early vertical slice and is
intentionally behind the docs; this page records the exact gaps and the order
in which the compiler is brought back into alignment.

## Policy

1. **Docs are canonical.** When the compiler and docs disagree, the compiler is
   wrong. Do not reintroduce legacy spellings into docs as alternatives.
2. **No parallel legacy syntax.** The v0.1 `println` builtin is a temporary
   artifact and must be removed when the first alignment milestone lands.
   `console.log` is the only output builtin in the target language.
3. **No feature work outside the alignment order** below without updating this
   page. New language features should ship with tests and doc updates together.
4. **Design questions are settled before implementation.** The previously open
   memory/OOP questions have been decided in
   [memory.md](memory.md), [oop.md](oop.md), [syntax.md](syntax.md),
   [grammar.md](grammar.md) and [runtime.md](runtime.md).

## v0.1 implemented today

From `internal/` and the root README:

- Lexer, recursive-descent parser, type checker, typed IR, C11 backend, CLI
  (`tsnc build`, `tsnc backends`, `tsnc version`).
- Functions, recursion, `let` (mutable only; no `const`), assignment.
- Blocks, `if`/`else if`/`else`, `while`, `return`.
- Types: `i32`, `i64`, `bool`, `void` only.
- Integer literals (decimal) and bool literals; arithmetic/comparison/logical
  operators on `i32`/`i64`/`bool`.
- Builtin `println(x)` for `i32`, `i64`, `bool` only.
- No strings, arrays, classes, structs, interfaces, generics, `const`,
  floats, `uN`/other `iN`, `number`, `Option`, `console.log`, object literals,
  `new`, parameter modes, reference counting, drop, or borrow checker.

## v0.1 vs target docs (gap table)

| Area | v0.1 compiler | Target docs |
| --- | --- | --- |
| Output | `println(x)` | `console.log(x)`; `println` removed |
| Bindings | `let` only | `let` mutable, `const` immutable ([memory.md](memory.md#bindings-let-vs-const)) |
| Integers | `i32`, `i64` | `i8/i16/i32/i64`, `u8/u16/u32/u64` |
| Floats | none | `f32`, `f64`, `number` = `f64` |
| Floats/bool/string output | int/bool only | overloads in [runtime.md](runtime.md#consolelogvalue-void) |
| Parameter modes | none (by value only) | `value`, `mov`, `ref`, `mut ref` |
| Classes/structs/interfaces | none | [oop.md](oop.md) |
| Grammar | strict subset (`function`, `let`, `println`) | [grammar.md](grammar.md) |
| Strings/arrays/runtime | none | [runtime.md](runtime.md) |
| Generics/dispatch | none | [oop.md](oop.md#generics-and-dispatch) |
| Memory model | C primitives only | RC handles, borrow checker, drop, clone |

## Alignment milestones

Execute in order. Each milestone must update tests (`go test ./...`),
examples, root README status, and this page.

### M1 — Surface syntax and primitive types (first)

- Add `const` binding (immutable binding; reject assignment, move-out and
  passing as `mut ref`; for a non-reference `const` value reject mutable
  borrow; for reference handles allow mutation through the handle and `mut`
  receiver calls unless `readonly`, per
  [memory.md](memory.md#bindings-let-vs-const)).
- Rename the output builtin to `console.log` (lex/parse `console.log(...)` as
  a builtin call; reject extra args and unsupported argument types). Remove
  `println`; update `examples/*.tsn` and tests.
- Implement all integer types `i8/i16/i32/i64`, `u8/u16/u32/u64` with
  wrapping arithmetic, range-checked literals, and signed/unsigned `console.log`
  formatting.
- Implement `f32`, `f64` and the `number` alias; float literals; IEEE 754
  arithmetic/comparisons; deterministic float formatting per
  [runtime.md](runtime.md).
- Division/modulo by zero and signed division overflow trap via a minimal
  `tsn_rt_panic` helper shipped in M1; M2 adds the full runtime library.
- Parser follows [grammar.md](grammar.md) for the implemented subset.

### M2 — Strings, arrays, runtime (RC foundation)

- Add the full `runtime/` C library (header, RC retain/release, panic, string,
  array, Option helpers) and link it in the C backend.
- Implement `string` (immutable, reference-counted, literal sentinel), string
  literals/escapes, `+`, `==`/`!=`, `.length`, `.clone()` (handle retain),
  `console.log(string)`.
- Implement `T[]` (reference-counted, bounds-checked, element helper
  callbacks), array literals, indexing, index assignment, `.length`, `.clone()`
  (deep clone when element type is Clone).
- Emit reference-count retain/release and per-type helpers in generated code.

### M3 — Classes, structs, interfaces, object literals

- Parse/typecheck/emit classes (fields, visibility, `readonly`, constructor and
  implicit default constructor, definite field initialization, methods,
  receiver sugar/explicit receivers, static methods), structs (`copy struct`),
  interfaces (properties, methods, default methods, supertraits, associated
  types).
- Nominal `implements`; structural object literals for `struct`s only (pure-data
  interface literals arrive with trait objects in M4); classes via `new` only.
- Custom `drop(mut ref this)` and compiler-synthesized/custom clone capability
  (`Clone` classification and deep `clone()` for concrete types).
- `Option<T>` constructors `Some`/`None`, equality where `T` supports it
  (pattern matching remains deferred).

### M4 — Generics and dispatch

- Generic functions/classes/structs/interfaces with monomorphization.
- Bounds `T: A + B` and built-in `Clone` bound, associated type bindings, no
  turbofish; enforce `value: T` Clone requirements at each instantiation.
- Object-safe interfaces as value types: reference-counted trait-object fat
  handles with vtables, including class coercion and pure-data interface object
  literals; reject non-object-safe method shapes.
- Trait objects are not Clone in v0.1.

### M5 — Ownership, borrow checking, RAII verification

- Implement parameter modes (`value`, `mov`, `ref`, `mut ref`), call-site
  inference of mode from signatures, and parameter binding rules.
- Move checker for non-Copy value types; reference-count insertion, implicit
  clone calls for `value` parameters, and destructor calls.
- Borrow checker for places (`ref`/`mut ref`, receiver borrows), NLL-style
  last-use, borrow-return elision, `const`/`readonly` enforcement, no references
  in fields/locals.

## Out of scope for the alignment

`weak<T>`, interior mutability, `Arc`/concurrency, `unsafe`/FFI, pattern
matching/destructuring, slices, `push`/`pop` arrays, interface static members,
generic methods on interfaces, dynamic trait objects for structs, and dynamic
`.clone()` for trait objects remain deferred as documented in
[memory.md](memory.md) and [oop.md](oop.md).
