# TSN Object-Oriented Programming

## Design principle

TSN keeps TypeScript-like syntax and layers a Rust-like semantic model on top
of it:

- A **class** is data plus behavior: a `struct` with an `impl` block.
- An **interface** is a contract with optional default behavior: a `trait`.
- **Implementation inheritance is not allowed.** There is no `extends` between
  classes.
- Code reuse happens through **composition** and **interfaces**, not class
  hierarchies.

This removes fragile base classes, diamond inheritance, constructor chaining and
complex object layouts, while keeping a familiar TypeScript-like surface.

## Classes: struct + impl

A TSN class declares fields, a constructor and methods. It behaves like a Rust
`struct` with an `impl` block: the instance owns its data (see
[memory.md](memory.md)), and methods are functions that receive `this`.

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
        print(this.name);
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
- `constructor(...)` maps to an associated function `User::new(...) -> Self`.
- `this` in TSN maps to `self` in Rust.
- Fields are owned by the instance. Moving the instance moves its fields.
- Visibility: `private` limits access to the class body; `public` exposes it.
  Since there is no inheritance, `protected` has no meaning and is rejected.
- The constructor is responsible for initializing every field.
- There is no `super`, because classes never have a parent class.

### Instance creation

TSN keeps TypeScript-style `new`:

```tsn
let user = new User("An", 20);
user.introduce();
```

`new User(args...)` is lowered to `User::new(args...)`.

> **TBD:** whether `new` is sugar only, or whether class instances can also be
> constructed with an explicit associated constructor such as `User.new(...)`.

## Interfaces: traits

An interface defines required methods and may provide default method bodies.
It carries no state (no fields).

TSN:

```tsn
interface Animal {
    sound(): string;

    eat(): void {
        print("Eating...");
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
- A method with a body is a default method, equivalent to a default trait
  method.
- `class Dog implements Animal` maps to `impl Animal for Dog`.
- A class must implement every interface method that has no default body.
  Default methods may be overridden.
- Interfaces cannot declare fields or constructors.
- A class may implement multiple interfaces.
- Using an interface as a value type requires dynamic dispatch (vtable / fat
  pointer) or monomorphization for generic bounds — an implementation detail
  to be decided per backend.
- Multiple interface composition is allowed:
  `class Dog implements Eatable, Runnable`.

### Interface inheritance (proposed)

`interface A extends B` is proposed to mean a Rust supertrait: `A` requires all
of `B`'s methods and can add more. It inherits behavior contracts only, never
state. This remains *TBD* until confirmed.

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

Instead, describe capabilities with interfaces and share code with
composition:

```tsn
class Animal {
    protected name: string; // NOTE: `protected` is rejected; use private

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
        print("Dog eating");
    }

    run(): void {
        print("Dog running");
    }
}
```

> Note: because `protected` is rejected, the `name` field in the example above
> should be `private`.

## Composition

When one class needs another's behavior, it owns or references an instance of
that class as a field and delegates explicitly.

TSN:

```tsn
class Engine {
    start(): void {
        print("Engine started");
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

The field is owned by `Car`; constructing a `Car` moves the `Engine` into it.

## Compiler mapping summary

| TSN construct                         | Rust equivalent                              |
| ------------------------------------- | -------------------------------------------- |
| `class Name { ... }`                  | `struct Name { ... }` + `impl Name { ... }`  |
| field `private x: T`                  | private field `x: T`                         |
| `constructor(...)`                    | `fn new(...) -> Self`                        |
| method `f(...)`                       | `fn f(&self, ...)` (receiver rules *TBD*)    |
| `interface I { ... }`                 | `trait I { ... }`                            |
| interface method with body            | default trait method                         |
| `class C implements I`                | `impl I for C`                               |
| `class C extends P`                   | **not supported** (compile error)            |
| composition field `engine: Engine`    | struct field `engine: Engine`                |
| `this`                                | `self`                                       |

## Open questions

1. **Instance semantics:** is a class value a Rust-style value type (owned,
   moved by default), or a heap reference? Mapping to `struct + impl` implies
   value semantics. If shared references are needed, they should be explicit
   (e.g. `ref<T>` / `Box<T>`), not implicit like TypeScript classes.
2. **Constructor syntax:** `new User(...)` sugar only, or also
   `User.new(...)`? Are multiple constructors allowed (named constructors), or
   exactly one `constructor`?
3. **Method receivers and mutability:** do methods implicitly take `&self`, or
   does TSN distinguish `&self`/`&mut self` via a `mut` marker? Are fields
   mutable by default (TypeScript style) or immutable unless marked `mut`
   (Rust style)?
4. **Field visibility default:** `public` by default (TypeScript) or `private`
   by default? Is `readonly` supported?
5. **Interface inheritance:** confirm `interface A extends B` as supertrait.
6. **Dispatch:** how are interface values represented? Dynamic dispatch by
   default (trait objects) with generic monomorphization later, or the reverse?
7. **Generics:** generic classes/interfaces (monomorphized like Rust) are not
   specified yet.
8. **Type names:** settle the primitive type set. Examples use `u8`, `i32`,
   `i64`, `bool`, `string`, `void`; `number` from TypeScript is not used.
