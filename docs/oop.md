# TSN Object-Oriented Programming

## Design principle

TSN keeps TypeScript-like syntax and layers a Rust-like semantic model on top of
it:

- A **class** is data plus behavior: a `struct` with `impl` blocks.
- An **interface** is a contract with optional default behavior: a `trait`.
- **Implementation inheritance is not allowed.** There is no `class ... extends`
  between classes.
- Code reuse happens through **composition** and **interfaces**.
- `interface A extends B` means **supertrait composition** (behavior contract
  only); `class C implements A` means **trait conformance**.
- All member access uses `.` (never `::`). Output uses `console.log(...)`.
- Type names follow the TSN type system: `number` is an alias of `f64`;
  `iN`, `uN`, `fN` are also available (see [syntax.md](syntax.md)).

This removes fragile base classes, diamond inheritance of state, constructor
chaining and complex object layouts.

## Classes: struct + impl

TSN:

```tsn
class User {
    private name: string;
    private age: u8;

    constructor(name: string, age: u8) {
        this.name = name;
        this.age = age;
    }

    public introduce(): void {
        console.log(this.name);
    }
}
```

Equivalent Rust:

```rust
struct User {
    name: String,
    age: u8,
}

impl User {
    fn new(name: String, age: u8) -> Self {
        Self { name, age }
    }

    fn introduce(&self) {
        print(self.name);
    }
}
```

### Semantics

- `class User` maps to `struct User` + `impl User`.
- `this` in TSN maps to Rust `self`.
- Visibility is **public by default**. Supported modifiers:
  - `public` — accessible from outside.
  - `private` — accessible only inside the class body.
  - `readonly` — field can be assigned during construction but not mutated
    afterwards.
  - `protected` is **not supported** (there is no inheritance) and is a
    compile error.
- The constructor initializes `readonly` and private fields.
- There is no `super`, because classes never have a parent class.

### Constructors and named factories

**Decided:** keep TypeScript-style `new Type(...)` for the primary constructor.

| TSN syntax                  | Meaning                          |
| --------------------------- | -------------------------------- |
| `new User(...)`             | Call the primary constructor     |
| `User.fromJson(...)`        | Call a static named factory      |
| `User.withDefaultAge(...)`  | Call a static named factory      |
| `user.introduce()`          | Call an instance method          |

Primary constructor:

```tsn
class User {
    private name: string;
    private age: u8;

    constructor(name: string, age: u8) {
        this.name = name;
        this.age = age;
    }

    static fromJson(json: string): User {
        // Parse JSON and create User
    }

    static withDefaultAge(name: string): User {
        return new User(name, 18);
    }

    introduce(): void {
        console.log(this.name);
    }
}

let user1 = new User("Alice", 20);
let user2 = User.fromJson(json);
let user3 = User.withDefaultAge("Bob");
```

Rules:

- `new User(...)` invokes the primary `constructor(...)`.
- Named factories are ordinary **static methods** returning the class type; no
  separate constructor declaration syntax is needed.
- Static factories are invoked via the type name with `.`:
  `User.fromJson(...)`, `User.withDefaultAge(...)`.
- `new` only creates an instance; it does **not** imply garbage collection.
  Ownership and borrowing are still checked by the compiler.
- Rust mapping: `new User(...)` maps to `User::new(...)`;
  `User.fromJson(...)` maps to `User::from_json(...)` returning `Self`.

### Object / array / class instance semantics

Object literals, arrays and class instances are **shared reference values**
(decided):

- Mutating a field through one reference is visible through all references to
  the same object.
- Reassigning a variable or parameter only rebinds that local reference; it
  does not change what other references point to.
- Passing a reference type by value (`value: T`) copies the reference handle
  (shallow), not a deep clone.
- `const` prevents reassigning the binding but does not prevent field mutation
  (unless the field is `readonly`).

See [memory.md](memory.md#object--array--class-instance-references) for
details.

## Methods and receivers

The receiver (`this`) is part of the method signature, not an annotation on the
method name. This follows Rust's principle that mutability belongs to the
receiver (`&mut self`), not to the method name.

### Receiver forms

| TSN syntax                | Rust equivalent | Semantics                  |
| ------------------------- | --------------- | -------------------------- |
| `method(ref this, ...)`   | `&self`         | Immutable borrow           |
| `method(mut ref this, ...)` | `&mut self`   | Mutable borrow             |
| `method(this, ...)`       | `self`          | Move ownership of instance |

```tsn
class User {
    private name: string;

    // Immutable borrow
    getName(ref this): string {
        return this.name;
    }

    // Mutable borrow
    setName(mut ref this, name: string): void {
        this.name = name;
    }

    // Take ownership
    consume(this): string {
        return this.name;
    }
}
```

### Receiver sugar (decided)

A short form is allowed for the two borrow receivers:

| Sugar syntax           | Explicit equivalent                | Rust equivalent |
| ---------------------- | ---------------------------------- | --------------- |
| `method(...)`          | `method(ref this, ...)`            | `&self`         |
| `mut method(...)`      | `method(mut ref this, ...)`        | `&mut self`     |

- `method()` defaults to an **immutable receiver** (same as TypeScript
  ergonomics, Rust borrow semantics).
- `mut method()` is sugar for a mutable receiver.
- Move receiver has **no sugar**: it must be written explicitly as
  `method(this, ...)`.
- A method must be declared in only one form: sugar and explicit syntax cannot
  both declare the same method (duplicate declaration error).

```tsn
class Counter {
    private value: number;

    constructor() {
        this.value = 0;
    }

    // Sugar of getValue(ref this)
    getValue(): number {
        return this.value;
    }

    // Sugar of increment(mut ref this)
    mut increment(): void {
        this.value++;
    }

    // Move receiver (no sugar)
    consume(this): number {
        return this.value;
    }
}
```

Usage:

```tsn
let counter = new Counter();

let value = counter.getValue();  // immutable borrow

counter.increment();             // mutable borrow

let result = counter.consume();  // moves ownership of counter
// counter can no longer be used here (compile error)
```

Compiler checks:

- `getValue()` / `mut increment()` borrow rules follow the receiver mode.
- Field mutation is only allowed through a mutable receiver (`mut ref this`) or
  during construction.
- After a move-receiver call (`consume(this)`), the instance variable cannot be
  used again.

### Static and instance namespaces (decided)

Static methods and instance methods **may share the same name**, because they
are resolved by the call receiver and live in separate namespaces:

```tsn
class Counter {
    private value: number;

    constructor() {
        this.value = 0;
    }

    static reset(): Counter {
        return new Counter();
    }

    mut reset(): void {
        this.value = 0;
    }
}

let counter = Counter.reset(); // static method
counter.reset();               // instance method
```

- Static call: `Counter.reset()` (callee is a type name).
- Instance call: `counter.reset()` (callee is a value).
- Duplicate declarations within the same namespace remain an error.

## Interfaces: traits

An interface defines required methods and may provide default method bodies.
It carries no state (no fields).

TSN:

```tsn
interface Animal {
    sound(): string;

    eat(): void {
        console.log("Eating...");
    }
}

class Dog implements Animal {
    sound(): string {
        return "Woof";
    }
}
```

Equivalent Rust:

```rust
trait Animal {
    fn sound(&self) -> String;

    fn eat(&self) {
        print("Eating...");
    }
}

impl Animal for Dog {
    fn sound(&self) -> String {
        String::from("Woof")
    }
}
```

### Semantics

- `interface` maps to a Rust `trait`.
- A method with a body is a default method (`trait` default method).
- An interface method with no receiver sugar defaults to an immutable receiver
  `ref this` (see receiver contracts below).
- `class Dog implements Animal` maps to `impl Animal for Dog`.
- A class must implement every interface method that has no default body.
  Default methods may be overridden.
- Interfaces cannot declare fields, constructors or state.
- A class may implement multiple interfaces:
  `class Dog implements Eatable, Runnable`.
- Using an interface as a value type requires dynamic dispatch (vtable / fat
  pointer) or monomorphization for generic bounds (implementation detail per
  backend).

### Receiver contracts in interfaces

Interfaces may declare the receiver explicitly:

```tsn
interface Drawable {
    draw(ref this): void;
}

interface Movable {
    move(mut ref this, x: number, y: number): void;
}

interface Disposable {
    dispose(this): void;
}
```

Implementation must be **compatible with the receiver contract**:

- `ref this` (or sugar `method()`) implements a `ref this` contract.
- `mut ref this` (or sugar `mut method()`) implements a `mut ref this`
  contract.
- `this` (move) implements a move contract.
- An immutable-receiver contract cannot be implemented with a mutable receiver,
  and vice versa; the receiver mode must match the contract. Sugar and explicit
  forms are equivalent spellings of the same receiver.

```tsn
class Canvas implements Drawable, Movable {
    draw(): void {              // OK: sugar for draw(ref this)
        // ...
    }

    move(mut ref this, x: number, y: number): void {
        // ...
    }
}
```

## Supertraits: interface extends interface

`interface A extends B` means `A` requires everything `B` requires (Rust
supertrait). It inherits behavior contracts and default methods only — never
fields or state. `extends` is **only** valid between interfaces.

### Multiple supertraits

```tsn
interface Animal {
    sound(): string;
}

interface Runnable {
    run(): void;
}

interface Dog extends Animal, Runnable {
    bark(): void;
}
```

A class implementing `Dog` must provide `sound()`, `run()` and `bark()`:

```tsn
class GoldenRetriever implements Dog {
    sound(): string {
        return "Woof";
    }

    run(): void {
        console.log("Running");
    }

    bark(): void {
        console.log("Barking");
    }
}
```

### Supertraits with default methods

```tsn
interface Animal {
    sound(): string;

    introduce(): void {
        console.log(this.sound());
    }
}

interface Pet extends Animal {
    play(): void;
}

class Dog implements Pet {
    sound(): string {
        return "Woof";
    }

    play(): void {
        console.log("Playing");
    }
}
```

`Dog` automatically gets `introduce()` through `Pet extends Animal`. The
compiler resolves inherited default methods from the supertrait chain.

### Multi-level supertraits

```tsn
interface Entity {
    id(): number;
}

interface Serializable extends Entity {
    serialize(): string;
}

interface Persistable extends Serializable {
    save(): void;
}

class User implements Persistable {
    id(): number {
        return 1;
    }

    serialize(): string {
        return "{}";
    }

    save(): void {
        console.log("Saved");
    }
}
```

Chain: `Entity` → `Serializable` → `Persistable` → `User`.

### Generic supertraits

```tsn
interface Comparable<T> {
    compare(ref other: T): number;
}

interface Sortable<T> extends Comparable<T> {
    sortKey(): number;
}
```

`Sortable<T>` requires implementors to also satisfy `Comparable<T>`.
(Parameter borrow syntax `ref other: T` maps to Rust `&T`; see
[syntax.md](syntax.md#parameter-passing-modes).)

### Supertrait rules

| Rule                                   | Decision                         |
| -------------------------------------- | -------------------------------- |
| Multiple supertraits                   | Allowed                          |
| Circular inheritance                   | Forbidden (compile error)        |
| Generic supertraits (`extends Foo<T>`) | Allowed                          |
| Default methods                        | Allowed                          |
| Field inheritance                      | Not allowed                      |
| State inheritance                      | Not allowed                      |
| Method implementation inheritance      | Allowed via default methods only |
| Override default method                | Allowed                          |
| Associated types                       | Allowed (syntax TBD)             |
| `class extends class`                  | Forbidden (compile error)        |

### Default method conflicts

If two supertraits provide a default method with the same name/signature, the
compiler must **not** silently pick one. The implementing class must provide its
own implementation.

```tsn
interface A {
    hello(): void {
        console.log("Hello A");
    }
}

interface B {
    hello(): void {
        console.log("Hello B");
    }
}

interface C extends A, B {}

// Compiler requires an explicit implementation to resolve ambiguity:
class Example implements C {
    hello(): void {
        console.log("Hello Example");
    }
}
```

If a class implements `C` without implementing `hello()`, it is a compile
error.

## No implementation inheritance

`class Dog extends Animal` is a compile error. Inheriting fields and method
implementations is deliberately excluded.

Not allowed:

```tsn
class Animal {
    eat(): void { ... }
}

class Dog extends Animal { // ERROR: class inheritance is not supported
    bark(): void { ... }
}
```

Instead, describe capabilities with interfaces:

```tsn
class Animal {
    private name: string;

    constructor(name: string) {
        this.name = name;
    }
}

interface Eatable {
    eat(): void;
}

interface Runnable {
    run(): void;
}

class Dog implements Eatable, Runnable {
    eat(): void {
        console.log("Dog eating");
    }

    run(): void {
        console.log("Dog running");
    }
}
```

> Note: the legacy example used `protected name`; `protected` is rejected.
> Use `private` here.

## Composition

When one class needs another's behavior, it owns or references an instance of
that class as a field and delegates explicitly.

```tsn
class Engine {
    start(): void {
        console.log("Engine started");
    }
}

class Car {
    private engine: Engine;

    constructor(engine: Engine) {
        this.engine = engine;
    }

    start(): void {
        this.engine.start();
    }
}
```

Rust mapping:

```rust
struct Car {
    engine: Engine,
}

impl Car {
    fn new(engine: Engine) -> Self {
        Self { engine }
    }

    fn start(&self) {
        self.engine.start();
    }
}
```

## Compiler mapping summary

| TSN construct                              | Rust equivalent                                  |
| ------------------------------------------ | ------------------------------------------------ |
| `class Name { ... }`                       | `struct Name { ... }` + `impl Name { ... }`      |
| field `private x: T`                       | private field `x: T`                             |
| `readonly` field                           | immutable field / `pub` getter                   |
| `constructor(...)`                         | associated fn `Name::new(...) -> Self`           |
| `new User(...)`                            | `User::new(...)`                                 |
| `static fromJson(...): User`               | associated fn `User::from_json(...) -> Self`     |
| `User.fromJson(...)`                       | `User::from_json(...)`                           |
| `method(ref this, ...)` / `method(...)`    | `fn method(&self, ...)`                          |
| `method(mut ref this, ...)` / `mut method(...)` | `fn method(&mut self, ...)`                 |
| `method(this, ...)`                        | `fn method(self, ...)`                           |
| `static method(...)`                       | associated fn `Type::method(...)`                |
| `interface I { ... }`                      | `trait I { ... }`                                |
| interface method with body                 | default trait method                             |
| interface receiver `ref this` / `mut ref this` / `this` | matching trait method receiver       |
| `interface A extends B`                    | `trait A: B`                                     |
| `interface A extends B, C`                 | `trait A: B + C`                                 |
| `interface A<T> extends B<T>`              | `trait A<T>: B<T>`                               |
| `class C implements I`                     | `impl I for C`                                   |
| `class C extends P`                        | **not supported** (compile error)                |
| composition field `engine: Engine`         | struct field `engine: Engine`                    |
| `this`                                     | `self`                                           |
| member access `obj.member` / `Type.fn()`   | `.` for fields/methods; associated items use `::` in Rust, `.` in TSN |
| `console.log(x)`                           | `print` / `println!` (runtime/builtin)           |
| `number`                                   | `f64`                                            |

## Open questions

1. **Object literals and structural typing:** the example uses
   `const user: User = { name: "Cũ" }` with `interface User`. Whether
   interfaces are implemented nominally (`implements`) or structurally for
   object literals (or both) is *TBD*. Do not use object literals for classes
   with private fields as a canonical example until this is decided.
2. **Associated types:** allowed by decision, but syntax and constraints are
   *TBD*.
3. **Generic interfaces and dispatch:** syntax for `class C implements I<T>`,
   monomorphization vs trait objects, and object-safety rules for generic
   methods/interfaces are *TBD*.
4. **`readonly` with shared references:** is `readonly` enforced through all
   references/aliases at compile time?
5. **Static and instance same-name resolution details:** decided allowed;
   resolution rules on edge cases (shadowing in expressions, interface static
   methods) remain to be formalized.
6. **`mut ref this` on interface default methods** and receiver variance for
   supertrait default methods need compiler-level specification.
