# TSN Documentation

- [Syntax and Core Conventions](syntax.md) — primitive types, bindings,
  parameter modes, declarations, member access and output.
- [Formal Grammar (EBNF)](grammar.md) — normative grammar for parser and tests,
  including generics, receivers, object literals and associated types.
- [Object-Oriented Programming](oop.md) — classes as `struct + impl`,
  interfaces as traits, supertraits, no implementation inheritance, object
  literals/typing, generics and dispatch.
- [Memory Safety](memory.md) — reference-counted shared handles, ownership,
  moves, borrowing, RAII, `Copy`/`Clone`/destructors, reference-type behavior.
- [Runtime and Builtins](runtime.md) — C runtime layout, strings, arrays,
  `console.log` overloads and formatting, `panic`, arithmetic rules.
- [Compiler Status and Alignment](status.md) — v0.1 gaps and the ordered plan
  to bring the compiler in line with the docs.
- [Project README](../README.md) — compiler status, CLI, architecture and build
  instructions.

> The docs are the normative target language. The previously open design
> questions (reference-type ownership, borrow checker, object literals, clone /
> copy / destructor syntax, grammar, strings/arrays/runtime, dispatch and
> compiler alignment) are decided in these documents. Deferred items are listed
> in the relevant documents (`Deferred` sections in `memory.md` and `oop.md`,
> and `Out of scope` in `status.md`) and are not prerequisites for the v0.1
> alignment milestones.
