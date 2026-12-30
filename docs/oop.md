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
- Visibility is **public by default**. Visibility modifiers are:
  - `public` — accessible from outside.
  - `private` — accessible only inside the class body.
  - `protected` is **not supported** (there is no inheritance) and is a
    compile error.
- `readonly` is a field modifier, not a visibility modifier: a `readonly` field
  can be assigned during construction but not mutated afterwards.
- Visibility modifiers are allowed on class fields and methods. Struct
  fields/methods are always public; interface members have no visibility.
  Constructors and the destructor `drop` are always public in v0.1
  (constructor visibility is deferred; `drop` never takes a visibility
  modifier).
- A class with fields must declare a constructor; a class with no fields may
  omit it and gets an implicit public zero-argument constructor. Every field
  must be definitely assigned on all paths before the constructor returns.
- Fields have no default-initializer syntax in v0.1; constructors (classes) and
  object literals (structs/pure-data interfaces) initialize them.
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
        // Parse JSON and create User (illustrative)
        return new User("Unknown", 0);
    }

    static withDefaultAge(name: string): User {
        return new User(name, 18);
    }

    introduce(): void {
        console.log(this.name);
    }
}

let user1 = new User("Alice", 20);
let user2 = User.fromJson("{}");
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

Arrays, strings, class instances, trait-object handles and object literals
with a pure-data interface contextual type are **reference types**: non-null,
reference-counted shared owning handles (Rc-like), decided in
[memory.md](memory.md#reference-types-reference-counted-shared-handles). Object
literals with a `struct` contextual type are inline value types.

- Mutating a field through one reference is visible through all references to
  the same object.
- Reassigning a variable or parameter binding only rebinds that local binding;
  it does not change what other references point to.
- `const` reference handles allow mutation of non-readonly fields/properties
  and `mut` receiver calls, but the handle itself cannot be passed as a
  `mut ref` parameter (that would mutably borrow the binding slot); a mutable
  field/index/property reached through the handle may still be passed as
  `mut ref`. `const` non-reference values are read-only as a whole (no mutable
  borrow, field/index mutation, or move-out).
- Passing a reference type by value (`value: T`) retains/copies the reference
  handle (shallow), not a deep clone.
- The last handle released destroys the allocation deterministically.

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
- Field mutation is allowed only through a mutable receiver (`mut ref this` or
  its sugar `mut method()`) or during construction. A move receiver
  (`method(this)`) owns the instance but cannot mutate fields.
- After a move-receiver call (`consume(this)`), the instance variable cannot be
  used again.
- Calling a mutable receiver on a `const` reference handle is allowed because
  `this` is never assignable and the call mutates the shared object without
  rebinding the handle; `readonly` fields remain protected. Passing that handle
  to a free function's `mut ref` parameter is rejected because `mut ref`
  permits replacing the borrowed handle slot.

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

An interface defines required **properties** and **methods**, and may provide
default method bodies. It carries no state of its own: a property declaration
is a contract (getter/setter shape), not storage.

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
- A class must implement every interface method that has no default body and
  expose every required property with a compatible type/modifier.
  Default methods may be overridden.
- Interface members are public contracts: an implementing class field or
  method that satisfies an interface member must be `public` (the default); a
  `private` member does not satisfy an interface contract.
- Interfaces cannot declare constructors, storage, or static members. Property
  declarations are contracts satisfied by a class field (or by a matching
  property implementation in a future version).
- A class may implement multiple interfaces:
  `class Dog implements Eatable, Runnable`.
- Using an interface as a value type is a **trait object** (fat reference-counted
  handle with a vtable); using it as a generic bound is resolved by
  monomorphization. See [Generics and dispatch](#generics-and-dispatch).

### Interface properties

```tsn
interface User {
    name: string;
    readonly id: u64;
}
```

- `name: string` requires an implementing class to expose a public readable
  **and** writable field `name: string`, or an object literal to supply that
  field.
- `readonly id: u64` requires a public readable `readonly` field; the
  implementing field must also be `readonly` (a writable field cannot satisfy a
  `readonly` property contract because callers could rely on it not changing).
- A writable property cannot be satisfied by a `readonly` field.
- For a trait object, a writable property has a vtable getter and setter slot;
  a `readonly` property has only a getter slot.
- Reading a property is allowed through `ref this`/a `ref` borrow. Writing a
  property requires a mutable access path: an owned handle binding (including
  a `const` reference handle, because it does not rebind the handle) or a
  `mut ref` borrow. A `ref` borrow cannot write a property.
- Inside class methods, writing `this.x` requires a mutable receiver
  (`mut ref this`); constructing and initializing fields in the constructor is
  the exception.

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
| Associated types                       | Allowed (see [Associated types](#associated-types)) |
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

## Structs: value types

`struct` declares an inline value type (contrast with `class`, whose instances
are reference-counted shared handles; see [memory.md](memory.md)).

```tsn
struct Point {
    x: f64;
    y: f64;
}

let p: Point = { x: 1.0, y: 2.0 }; // contextual object literal
```

Rules:

- Struct fields are public; `readonly` fields are allowed.
- Structs have no constructors and are never created with `new`; they are
  initialized with an object literal (contextual type required) or copied/moved
  from an existing value.
- Structs may have methods with the same receiver rules as classes
  (`ref this` sugar `method()`, `mut ref this` sugar `mut method()`, move
  `method(this)`).
- `copy struct` opts into Copy semantics (all fields must be Copy; no custom
  destructor). Non-copy structs are move-only.
- Structs may `implements` interfaces and be used as generic bounds (resolved by
  monomorphization). A struct value cannot be coerced to an interface trait
  object in v0.1 (no implicit boxing).
- Structs can declare a destructor `drop(mut ref this): void` unless they are
  `copy struct`.

## Object literals and typing

**Decision:** classes are **nominal**; object literals are **structural** but
only against a declared contextual type. A **pure-data interface** is an
interface whose members are only data properties (readable/writable or
`readonly`); it has no required or default methods, no associated types and no
supertraits.

- A class type can only be created with `new Class(...)`. An object literal
  can never produce a class instance, even if all fields are public, because a
  class may have private fields, a constructor, invariants and a destructor.
- An object literal `{ name: "Cũ" }` is valid only where the expected type is
  known from context (a `let`/`const` annotation, function parameter, return
  type, class field, array element type, etc.):
  - a **struct**, or
  - a **pure-data interface**.
- An interface with required methods, default methods, associated types or
  supertraits cannot be satisfied by an object literal. Use `new` with a class
  (or a struct with methods) implementing that interface.
- All required properties must be present exactly once and have the expected
  type; unknown/excess properties are a compile error.
- `readonly` properties may be initialized once in the literal and are
  immutable afterwards. Non-readonly properties may be mutated through a
  mutable access path (owned handle binding, including `const` handle binding,
  or `mut ref`; never through `ref`).
- A literal with a `struct` contextual type is a value type stored inline. A
  literal with a pure-data interface contextual type is a **reference-type
  shared handle**: the compiler creates an anonymous record allocation plus a
  reference-counted trait-object handle whose synthesized vtable provides the
  property getter/setter slots (setter only for writable properties). The
  literal handle is reference counted like any other interface/trait-object
  handle and is not `Clone` in v0.1.
- Method shorthand, computed keys, spread and shorthand `{ name }` are not
  supported in v0.1; write `{ name: name }`.
- A bare object literal without a contextual type is a compile error (no
  anonymous structural type is inferred).

```tsn
interface User {
    name: string;
}

let u: User = { name: "Cũ" }; // OK: structural literal against pure-data interface
u.name = "Mới";              // OK: writable property, mutable path
let v: User = { name: "Mới", age: 20 }; // ERROR: excess property `age`

interface Greeter {
    greet(): void; // required method: object literal not allowed
}

class Account {
    private balance: i64;
    constructor(balance: i64) { this.balance = balance; }
}

let a: Account = { balance: 0 }; // ERROR: classes are nominal, use new Account(0)
```

Nominal rules for classes:

- `class C implements I` must be declared explicitly; a class with matching
  members does not implicitly implement `I`.
- Coercion from a class handle to an interface trait object is allowed wherever
  the class explicitly implements that interface (or a supertrait).
- `interface A extends B` means `A` requires `B`'s contract (supertrait), not
  structural inheritance of state.

## Generics and dispatch

TSN supports generic functions, classes, structs and interfaces using
angle-bracket type parameters: `Box<T>`, `Comparable<T>`.

```tsn
class Box<T> {
    private value: T;

    constructor(value: T) {
        this.value = value;
    }

    get(): T {
        return this.value;
    }

    mut set(value: T): void {
        this.value = value;
    }
}

function identity<T>(value: T): T {
    return value;
}

let b = new Box<i32>(42);
let y: i32 = identity(1); // OK: T inferred from expected type/arguments
```

### Bounds

- A type parameter may declare interface bounds inline:
  `function max<T: Comparable<T>>(a: T, b: T): T`.
- Multiple bounds use `+`: `T: A + B`.
- Because `a: T`/`b: T` use the default `value` mode, each instantiation with
  a non-Copy value type must also satisfy `T: Clone`; add an explicit `Clone`
  bound (`T: Comparable<T> + Clone`) when the bound must guarantee it for every
  instantiation.
- `Clone` is a built-in bound: `T: Clone` requires the type argument to satisfy
  the Clone capability defined in [memory.md](memory.md#clone-and-deep-clone).
  `Clone` is not an interface, not an object-safe trait-object type, and cannot
  be declared by user code.
- `value: T` parameters on generic declarations require `T` to be Copy, a
  reference handle, or Clone for each concrete instantiation. Thus
  `identity<T>(value: T)` is valid for primitives, reference handles and Clone
  structs/classes; an instantiation with a non-Copy, non-Clone value type is a
  compile error. Add `T: Clone` when the generic body itself calls `.clone()`.
- Generic argument lists on **function/method calls** are inferred; there is no
  turbofish syntax (`.` and `::` are not type-application operators in v0.1).
  If inference fails, annotate a binding or leave the value in an explicit
  context.
- `new Box<i32>(...)` may state class type arguments explicitly; they may be
  omitted only when every type parameter is inferable from constructor
  arguments or the expected type.

### Dispatch decision

| Construct | Dispatch | Mechanism |
| --- | --- | --- |
| Generic function/class/struct with concrete type args | Static | **Monomorphization**: one specialized copy per concrete type argument tuple |
| Interface used as a generic bound (`T: I`) | Static | Monomorphization; no vtable |
| Interface used as a value type (`let a: Animal = ...`) | Dynamic | **Trait object** fat handle: data pointer + vtable pointer, reference counted |
| Class method call on concrete class type | Static | Direct call by class |
| Default interface method | Static when class known; vtable slot through trait object | Same rules |

- Monomorphization is the default for generics; generic code does not carry
  runtime type information. Code size is controlled later by the optimizer
  (deduplication/outlining), not by changing semantics.
- An interface used as a value type is an owning reference-counted handle
  (`Rc<dyn Trait>`-like): coercing a class handle retains the allocation and
  attaches the vtable for `(Class, Interface)`. Dropping the trait object
  releases the reference count. A trait object is non-null and has the size of
  two pointers.
- Coercion to an interface type is allowed from a class that explicitly
  implements the interface (directly or via supertrait), and from an object
  literal whose contextual type is a pure-data interface. Passing to a `ref`/
  `mut ref` interface-typed parameter borrows the fat handle; dispatch uses the
  stored vtable.
- A trait-object vtable stores the final method slots (including inherited
  default methods and class overrides), property getter/setter slots (setter
  only for writable properties), and the concrete type's destroy helper.
  Dropping a trait-object handle calls `tsn_rt_release` with that helper.
- Trait objects are **not Clone** in v0.1; clone a concrete value before
  coercing it to an interface, or clone fields explicitly.
- A `struct` value can be used with interface bounds through monomorphization,
  but cannot be coerced to a trait object in v0.1.
- Default methods are dispatched through the class vtable when called through a
  trait object; when the concrete class is statically known they are direct
  calls.

### Object safety

An interface `I` can be used as a value type (trait object) only if it is
**object-safe**. Every method reachable through `I` (including supertrait
methods) must satisfy:

1. No method has its own method-level type parameters
   (`method<T>()` is rejected in interfaces).
2. No method returns `Self` (by value or by handle) or mentions `Self` in a
   parameter type in a way that would require the concrete erased type.
3. No method takes or returns a generic type that mentions `Self` except via
   the erased interface.
4. Associated types must be fully specified for the trait object
   (`Iterator<Item = i32>`); unconstrained associated types are not
   object-safe.
5. Static methods are not allowed on interfaces in v0.1.
6. All three receiver forms (`ref this`, `mut ref this`, `this`) are allowed in
   object-safe methods; calling a `this` (move) method through a trait object
   moves/drops the fat handle.
7. Supertrait contracts must themselves be object-safe when the supertrait is
   used as a trait object.

Violations are compile errors only when the interface is used as a value type;
the same interface may still be used as a generic bound if the method is usable
under monomorphization (generic methods are disallowed in interfaces entirely
in v0.1, so bound-only exceptions are limited to `Self`-returning methods).

### Associated types

An interface may declare an associated type with `type Name;`. An implementing
class binds it with `type Name = ConcreteType;` inside the class body.

```tsn
interface Iterator {
    type Item;

    next(mut ref this): Option<Item>;
}

class Range implements Iterator {
    private current: i32;
    private end: i32;

    type Item = i32;

    constructor(start: i32, end: i32) {
        this.current = start;
        this.end = end;
    }

    next(mut ref this): Option<i32> {
        if (this.current >= this.end) {
            return None;
        }
        let value = this.current;
        this.current = this.current + 1;
        return Some(value);
    }
}

function nextItem<T: Iterator<Item = i32>>(mut ref it: T): Option<i32> {
    return it.next();
}
```

Rules:

- Associated types are written `type Item;` in interfaces and
  `type Item = T;` in implementing classes/structs.
- Associated types have no default and no generic parameters in v0.1.
- In bounds and trait-object types they are constrained with
  `<Item = T>` (same syntax as generic argument lists, see
  [grammar.md](grammar.md#generics-and-types)).
- Associated types are nominal members of the interface; two interfaces may use
  the same associated type name independently.

### Generic interfaces

- Interfaces may have type parameters: `interface Comparable<T> { ... }`.
- A class implements an instantiated interface: `class User implements
  Comparable<User>`.
- An interface may extend an instantiated generic interface:
  `interface Sortable<T> extends Comparable<T> { ... }`.
- A generic interface used as a trait object must have all type arguments and
  associated types specified with concrete types
  (`let it: Iterator<Item = i32> = ...`).
- Generic methods on interfaces are not supported in v0.1 (they conflict with
  object safety and monomorphization rules).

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
| interface property `name: T`               | required getter/setter contract (field in implementor) |
| interface method with body                 | default trait method                             |
| interface receiver `ref this` / `mut ref this` / `this` | matching trait method receiver       |
| `interface A extends B`                    | `trait A: B`                                     |
| `interface A extends B, C`                 | `trait A: B + C`                                 |
| `interface A<T> extends B<T>`              | `trait A<T>: B<T>`                               |
| `type Item;` / `type Item = T;`            | associated type / associated type binding        |
| `class C implements I`                     | `impl I for C`                                   |
| `class C extends P`                        | **not supported** (compile error)                |
| `struct S { ... }`                         | `struct S { ... }` (inline value type)           |
| `copy struct S`                            | `#[derive(Copy)] struct S`                       |
| `new Box<i32>(1)`                          | `Box::<i32>::new(1)`                             |
| generic function `f<T>(...)`               | monomorphized generic `fn f<T>(...)`             |
| interface as value type                    | `Rc<dyn Trait>` fat handle                       |
| composition field `engine: Engine`         | struct field `engine: Engine`                    |
| `this`                                     | `self`                                           |
| member access `obj.member` / `Type.fn()`   | `.` for fields/methods; associated items use `::` in Rust, `.` in TSN |
| `console.log(x)`                           | `print` / `println!` (runtime/builtin)           |
| `number`                                   | `f64`                                            |

## Resolved design decisions

1. **Object literals and structural typing:** classes are nominal and only
   constructed with `new`; object literals are structural and only valid
   against a contextual `struct` or pure-data interface type (properties only,
   no methods, no associated types, no supertraits). Interface-typed literals
   are reference-counted handles with synthesized property accessor vtables.
   See [Object literals and typing](#object-literals-and-typing).
2. **Associated types:** syntax and bounds decided in
   [Associated types](#associated-types).
3. **Dispatch:** generics use monomorphization; interface value types use
   reference-counted vtable handles; object-safety rules are specified in
   [Generics and dispatch](#generics-and-dispatch). Trait objects are not Clone
   in v0.1.
4. **`readonly` with shared references:** enforced statically on every access
   through every alias/receiver (see
   [memory.md](memory.md#readonly)).
5. **Static vs instance namespace:** static calls resolve only when the receiver
   is a type name and instance calls only when the receiver is a value. A local
   variable named like a type shadows the type in the value namespace but not
   in type position; call syntax distinguishes them. Interfaces have no static
   members; `static` is only valid inside classes/structs.
6. **Default methods and receivers:** an interface default method is compiled
   with the receiver declared in the interface. Implementing methods must match
   the receiver contract exactly (immutable/mutable/move); no variance. A
   default method body sees `mut ref this` only if declared with it; calling a
   default method through a `ref` receiver requires the default method to have
   an immutable receiver.
7. **`Clone` capability:** built-in bound; primitives, `copy struct`, `string`,
   arrays and `Option<T>` (when `T` is Clone), and concrete structs/classes with
   synthesized or custom clone are Clone; trait objects are not Clone in v0.1;
   generic `value: T` instantiations require `T` to be Copy, a reference handle
   or Clone (see [memory.md](memory.md#clone-and-deep-clone)).
8. **Constructors and fields:** a class with fields must declare a constructor
   that definitely initializes every field; a fieldless class gets an implicit
   public zero-arg constructor; constructors are public in v0.1.

## Deferred (not blocking v0.1 implementation)

1. Multiple dispatch/operator overloading and implicit conversions beyond
   class-to-interface coercion.
2. Interface default methods accessing supertrait default methods with
   conflicting names beyond the explicit-override rule already decided.
3. Generic methods on interfaces and higher-kinded/generic associated types.
4. Pattern matching / destructuring for interfaces or `Option<T>`.
5. Static fields and associated constants.
6. Dynamic trait objects for structs (implicit boxing).
7. Dynamic `.clone()` for trait objects (interface handles).
