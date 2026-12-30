# TSN Grammar (EBNF)

Status: normative grammar for the target language (v1 draft). The v0.1
compiler implements a subset; see [status.md](status.md).

Conventions:

- `{ x }` = zero or more repetitions; `[ x ]` = optional; `|` = alternative;
  `( ... )` groups.
- Terminals in quotes are literal tokens. `Ident` and literals are defined in
  [Lexical structure](#lexical-structure).
- Whitespace and comments are skipped between tokens.
- The grammar is context-free; static restrictions that need context are listed
  in [Semantic constraints](#semantic-constraints).

## Lexical structure

### Keywords

```
let const function class struct interface implements extends
static public private readonly copy mut ref mov
this new return if else while
true false
type Self console Option Some None
```

Reserved primitive/type keywords:

```
i8 i16 i32 i64 u8 u16 u32 u64 f32 f64 number bool string void
```

`protected` is not a keyword; using it as a modifier is a parse error.
Keywords cannot be used as identifiers. `console`, `Some`, `None`, `Self`,
`type` are reserved and cannot be declared as names. `Clone` is a reserved
built-in bound name (it is not a value type) and `panic` is a reserved builtin
function name; neither may be declared by user code. `drop` and `clone` are
reserved method names (see Semantic constraints 5 and 6).

### Identifiers and literals

```
Ident      = ( letter | "_" ) { letter | digit | "_" } ;   (* not a keyword *)
letter     = "A".."Z" | "a".."z" ;
digit      = "0".."9" ;

IntLit     = DecLit | HexLit | BinLit ;
DecLit     = digit { digit | "_" } ;
HexLit     = "0" ("x" | "X") hexDigit { hexDigit | "_" } ;
BinLit     = "0" ("b" | "B") binDigit { binDigit | "_" } ;

FloatLit   = DecLit "." DecLit [ ExpPart ]
           | DecLit ExpPart ;
ExpPart    = ("e" | "E") [ "+" | "-" ] DecLit ;

StringLit  = '"' { StringChar | Escape } '"' ;
Escape     = "\\" ( '"' | "\\" | "n" | "r" | "t" | "0" | "u{" hexDigit{1,6} "}" ) ;
(* A raw newline inside a string literal is not allowed. Strings are UTF-8. *)
```

- `_` digit separators are ignored in numeric values.
- There is no `null`/`nil` literal and no character literal.
- `-` is a unary operator, not part of the literal token (see expressions).

### Comments

```
LineComment  = "//" { any char except newline } newline ;
BlockComment = "/*" { any char except "*/" } "*/" ;
```

Block comments do not nest.

## Programs and declarations

```
program        = { item } EOF ;

item           = functionDecl
               | classDecl
               | structDecl
               | interfaceDecl ;

functionDecl   = "function" Ident [ typeParams ]
                 "(" [ paramList ] ")" ":" returnType block ;

paramList      = param { "," param } [ "," ] ;
param          = paramMode Ident ":" type
               | receiverParam ;
receiverParam  = "this"
               | "ref" "this"
               | "mut" "ref" "this" ;

paramMode      = "mov"
               | "ref"
               | "mut" "ref" ;
```

- A bare `param` has mode `value` (no keyword).
- `receiverParam` is valid only as the **first** parameter of an instance
  method and is forbidden in constructors, free functions and static methods.
- `mov ref` is not valid; modes are exactly `value`, `mov`, `ref`, `mut ref`.

### Classes

```
classDecl      = "class" Ident [ typeParams ]
                 [ "implements" typeList ] "{" { classMember } "}" ;

classMember    = fieldDecl
               | constructorDecl
               | methodDecl
               | assocTypeDef ;

fieldDecl      = [ visibility ] [ "readonly" ] Ident ":" type ";" ;
visibility     = "public" | "private" ;

constructorDecl = "constructor" "(" [ paramList ] ")" block ;
```

- Constructors have no return type and no receiver parameter; `this` is
  available in their body.
- A class with fields must declare a constructor; a class with no fields may
  omit it and receives an implicit public zero-argument constructor.
- Constructors are public in v0.1 (constructor visibility is deferred). Every
  instance field must be definitely assigned in the constructor before it
  returns.
- Visibility defaults to `public`. `protected` is invalid. `readonly` is a
  field modifier, not a visibility modifier.
- Fields may not have type `void` or a borrowed type. Fields have no default
  initializer syntax in v0.1; constructors/struct literals initialize them.

### Structs

```
structDecl     = [ "copy" ] "struct" Ident [ typeParams ]
                 [ "implements" typeList ] "{" { structMember } "}" ;

structMember   = [ "readonly" ] Ident ":" type ";"   (* field *)
               | methodDecl
               | assocTypeDef ;
```

- Struct fields are public; visibility modifiers are not allowed.
- Structs have no constructors and cannot be instantiated with `new`.

### Interfaces

```
interfaceDecl  = "interface" Ident [ typeParams ]
                 [ "extends" typeList ] "{" { interfaceMember } "}" ;

interfaceMember = assocTypeDecl
                | propertyDecl
                | methodDecl ;

propertyDecl   = [ "readonly" ] Ident ":" type ";" ;
assocTypeDecl  = "type" Ident ";" ;
```

- `methodDecl` in an interface has no visibility and no `static`; its body is
  either absent (`;`) or a default method `block`.
- An interface method must be object-safe for trait-object use (semantic rule,
  see [oop.md](oop.md#object-safety)).

### Methods and receivers

```
methodDecl     = [ visibility ] [ "static" ] methodName "(" [ paramList ] ")"
                 ":" returnType ( block | ";" ) ;
methodName     = Ident
               | "mut" Ident ;
```

Receiver rules:

| Written form | Equivalent explicit form | Receiver |
| --- | --- | --- |
| `method(...)` | `method(ref this, ...)` | immutable borrow |
| `mut method(...)` | `method(mut ref this, ...)` | mutable borrow |
| `method(this, ...)` | — | move |
| `method(ref this, ...)` | — | immutable borrow |
| `method(mut ref this, ...)` | — | mutable borrow |
| `static method(...)` | — | no receiver; `this` forbidden |

- Using both `mut` before the name and an explicit receiver parameter is a
  parse/semantic error.
- `receiverParam` is valid only as the first parameter of an instance method
  and is forbidden in constructors, free functions and static methods.
- A method with no receiver parameter defaults to `ref this` sugar.
- `static` may not be combined with `mut` sugar or an explicit receiver
  parameter.
- A move receiver (`method(this, ...)`) cannot mutate fields; field mutation is
  allowed only through a mutable receiver (`mut ref this` / `mut method()`) or
  during construction.
- `drop` and `clone` are reserved method names: `drop` may only be declared as
  the destructor `drop(mut ref this): void`, and `clone` may only be declared
  as the custom clone `clone(): Self` / `clone(ref this): Self` (see Semantic
  constraints 5 and 6).
- Methods in classes and structs require a body; interface methods may end with
  `;` or provide a default body.
- The optional visibility modifier is valid only on class fields/methods;
  struct fields/methods are public and interface members have no visibility.
- `static` is valid only on class/struct methods; an interface may not declare
  static methods.
- Interface methods may not declare their own type parameters in v0.1.

### Generics and types

```
typeParams     = "<" typeParam { "," typeParam } ">" ;
typeParam      = Ident [ ":" bounds ] ;
bounds         = type { "+" type } ;

typeList       = type { "," type } ;
typeArgs       = typeArg { "," typeArg } ;
typeArg        = type
               | Ident "=" type ;        (* associated type binding *)

type           = [ "ref" | "mut" "ref" ] namedType { "[]" } ;
namedType      = "i8" | "i16" | "i32" | "i64"
               | "u8" | "u16" | "u32" | "u64"
               | "f32" | "f64" | "number"
               | "bool" | "string" | "void"
               | "Self"
               | "Option" "<" type ">"
               | Ident [ "<" typeArgs ">" ] ;

returnType     = type ;
```

Notes:

- `number` is an alias of `f64`.
- There is no `()` type; a function/method with no useful result uses `void`
  as its return type. `void` is valid only as a function/method `returnType`
  (not as a variable, field, parameter, array element, or generic argument).
- `ref T` / `mut ref T` are borrowed types. They are permitted only as
  `returnType` and (without the leading `ref`/`mut ref`, via `paramMode`) in
  parameters and receivers. They are forbidden as field types, property types,
  array element types, and variable annotations.
- `Option<T>` is a built-in generic type; `Some(x)` and `None` are its
  constructors.
- `Clone` is a built-in bound usable in `bounds` (`T: Clone`); it is not a
  value type, not an interface, and not usable as a trait object.
- `Type<Item = T>` uses the same `typeArg` list syntax for associated type
  bindings in bounds and trait-object types (see
  [Generics and types](#generics-and-types)).
- `Self` is valid inside class/struct/interface bodies and refers to the
  implementing type in `clone(): Self` and similar declarations.
- Generic arguments on function/method **calls** are inferred; the grammar has
  no turbofish. `new` may carry explicit type arguments:
  `new Box<i32>(1)`.
- Generic `value: T` parameters require `T` to be Copy, a reference handle, or
  `Clone`; the requirement is checked when a generic function/class is
  instantiated with a concrete `T`. An explicit `T: Clone` bound guarantees it
  for all instantiations.
- Lexer note: `>>` in nested generic type arguments (`Box<Box<i32>>`) is split
  into two `>` tokens by the type parser.
- Lexer note: `>=`/`<=` are comparison operators only in expression context;
  the parser disambiguates from generic `>` by context.

### Associated types

```
assocTypeDef   = "type" Ident "=" type ";" ;   (* in class/struct *)
```

## Statements

```
block          = "{" { statement } "}" ;

statement      = letStmt
               | constStmt
               | ifStmt
               | whileStmt
               | returnStmt
               | block
               | assignStmt
               | incDecStmt
               | exprStmt
               | ";" ;

letStmt        = "let" Ident [ ":" type ] "=" expr ";" ;
constStmt      = "const" Ident [ ":" type ] "=" expr ";" ;
                   (* initializer required; binding cannot be reassigned/moved *)

ifStmt         = "if" "(" expr ")" block
                 [ "else" ( ifStmt | block ) ] ;
whileStmt      = "while" "(" expr ")" block ;
returnStmt     = "return" [ expr ] ";" ;

assignStmt     = postfix "=" expr ";"
               | postfix ( "+=" | "-=" | "*=" | "/=" | "%=" ) expr ";" ;
incDecStmt     = postfix ( "++" | "--" ) ";" ;
exprStmt       = expr ";" ;
```

- Assignment and `++`/`--` are statements, not expressions, and have no value.
- The target of assignment or `++`/`--` must be a mutable place: identifier,
  field access, or index access (not a `const` binding, not a `readonly` field
  except field initialization in a constructor; struct/object literals
  initialize fields directly).
- `{` at statement position always starts a block, never an object literal.
- Declarations inside blocks are block-scoped. Redeclaring a name in the same
  block is an error; shadowing in a nested block is allowed.

## Expressions

Precedence from lowest to highest; all binary operators are left-associative.

```
expr           = orExpr ;

orExpr         = andExpr { "||" andExpr } ;
andExpr        = equality { "&&" equality } ;
equality       = comparison { ( "==" | "!=" ) comparison } ;
comparison     = additive { ( "<" | "<=" | ">" | ">=" ) additive } ;
additive       = multiplicative { ( "+" | "-" ) multiplicative } ;
multiplicative = unary { ( "*" | "/" | "%" ) unary } ;

unary          = ( "-" | "!" ) unary
               | postfix ;

postfix        = primary { postfixOp } ;
postfixOp      = "." Ident [ "(" [ argList ] ")" ]   (* field or method call *)
               | "[" expr "]" ;                      (* array index *)

primary        = literal
               | Ident [ "(" [ argList ] ")" ]        (* variable or free call *)
               | "this"
               | "(" expr ")"
               | arrayLit
               | objectLit
               | "new" Ident [ "<" typeArgs ">" ] "(" [ argList ] ")"
               | "console" "." "log" "(" expr ")"
               | "Some" "(" expr ")"
               | "None" ;

argList        = expr { "," expr } [ "," ] ;

arrayLit       = "[" [ expr { "," expr } [ "," ] ] "]" ;

objectLit      = "{" [ fieldInit { "," fieldInit } [ "," ] ] "}" ;
fieldInit      = Ident ":" expr ;

literal        = IntLit | FloatLit | StringLit | "true" | "false" ;
```

- Chained calls and field/index accesses are expressions:
  `a.b().c[0].d`.
- `obj.method(x)` parses as postfix `.` followed by a call; `f(x)` parses as a
  free function call (or constructor-like static call is `Type.method(x)`).
- Static calls use `Type.method(...)` where the receiver is a type name; there
  is no `::`.
- `new` is valid only for classes (semantic rule).
- `console.log` is the only form using the reserved `console` identifier; the
  grammar syntactically requires exactly one argument.
- Constructor `paramList` may not contain a receiver parameter.
- `Some(x)` takes exactly one argument; `None` takes none. Type arguments are
  inferred from context.
- Object literal fields require explicit `key: value` form (no shorthand, no
  methods, no computed keys, no spread).
- There is no `ref`/`mov` at call sites; borrow/move behavior comes from the
  callee signature.
- There are no closures/lambdas or function-type expressions in v0.1.
- A bare object literal at the start of an expression statement is parsed as a
  block; parenthesize if ever needed, though context-free object literals
  without an expected type are a compile error anyway.

## Semantic constraints

The following constraints are not expressible in EBNF.

1. **Main entry point:** a program must define `function main(): i32` or
   `function main(): void` with no parameters.
2. **`this`:** only available in non-static methods of classes/structs and in
   class constructors; not in free functions, static methods or struct
   literals (structs have no constructors).
3. **Object literals:** require an expected `struct` type or a **pure-data
   interface** (properties only; no required/default methods, no associated
   types, no supertraits); classes require `new`. All required fields must be
   present exactly once, with no excess fields, and types must match exactly.
   A literal with an interface contextual type is a reference-type handle with
   a synthesized vtable for property accessors; a literal with a struct
   contextual type is an inline value.
4. **Interfaces:** implementing classes must be nominal (`implements`),
   provide all required properties/methods, match receiver contracts exactly,
   and bind all associated types. Interface members have no visibility and no
   static members. Implementing class fields/methods that satisfy interface
   members must be public; a `private` member does not satisfy an interface
   contract. `extends` and `implements` lists name interfaces only (never
   classes, primitives, arrays or borrowed types); supertraits use concrete type
   arguments, and circular `extends` chains are compile errors. Property
   `name: T` requires readable/writable access; `readonly name: T` requires a
   readonly field/property. Writing a writable property requires a mutable
   access path (see constraint 10); `ref` borrows cannot write properties.
5. **Destructor:** `drop` is a reserved method name. Its only valid form is
   `drop(mut ref this): void`, declared at most once per class/struct; it is
   forbidden on `copy struct` and interfaces; any other declaration named
   `drop` is a compile error. It cannot be called explicitly, cannot let `this`
   escape, and cannot be generic, static, or have visibility (`mut drop()` is
   rejected).
6. **Clone capability:** `Clone` is a built-in bound/capability, not a normal
   interface. Primitives and `copy struct` are Clone (clone = copy); `string`
   is Clone (handle retain); `T[]` and `Option<T>` are Clone when `T` is Clone;
   a class/struct is Clone if it declares a custom `clone(): Self` or all its
   fields are Clone (compiler-synthesized deep clone). Trait objects (interfaces
   used as values) are not Clone in v0.1. `clone` is a reserved method name: a
   custom clone has the immutable receiver contract (`clone(): Self` or
   `clone(ref this): Self`), no other parameters, return type `Self`, and no
   visibility, generic or static modifiers; interfaces cannot declare `clone`.
   `.clone()` is valid only on Clone types.
7. **Generic Clone requirement:** `value: T` requires `T` to be Copy, a
   reference handle, or Clone. For a generic type parameter this is checked at
   each instantiation; an explicit `T: Clone` bound guarantees it. A custom
   `clone` body may call `.clone()` on a generic `T` only when `T: Clone`.
8. **`copy struct`:** requires all fields Copy, forbids reference-type fields
   and custom `drop`; copy structs are Clone automatically.
9. **Generic calls:** function/method type arguments are inferred; no
   turbofish. `new` type arguments may be omitted only if inferable. Generic
   interface methods are forbidden in v0.1. Interface bound names resolve to
   interfaces and the built-in `Clone` bound.
10. **Const and parameter bindings:** `const` bindings cannot be assigned,
    moved out of, or passed as `mut ref` arguments. A non-reference `const`
    value is read-only as a whole: it cannot be mutably borrowed or have its
    fields/indexes mutated (a handle field inside it still points to shared
    contents, but the field slot itself is read-only). For reference-type
    handles, mutable access through the handle (field/index/property mutation
    and `mut` receiver calls) is allowed because it does not rebind the handle;
    `readonly` still applies. `value`/`mov` parameters are owned mutable local bindings;
    assigning them rebinds only the parameter. `ref` parameters are read-only
    borrows. `mut ref` parameters are mutable borrows of the caller's place:
    assigning to a `mut ref` parameter writes through to that place (RHS
    evaluated first, then old value dropped), and fields/indexes/properties can
    be mutated. `this` is never assignable. Arguments to `ref`/`mut ref`
    parameters must be place expressions (variable, field, index or property);
    a `const` binding itself cannot be passed as `mut ref`, but mutable
    fields/indexes/properties reached through a `const` reference handle may be
    (they are shared contents, not the handle binding).
11. **Readonly:** assignment to a `readonly` field or property is allowed only
    as `this.field = ...` in the constructor of its declaring class, or as a
    field initializer in a struct/object literal; it cannot be assigned on
    another instance. `readonly` is enforced statically through every alias,
    borrow, receiver and interface access.
12. **Visibility:** `public` is the default; `private` members (fields or
    methods) are accessible only within the declaring class body; visibility
    is not allowed on struct/interface members; constructors are public in
    v0.1; `protected` is rejected.
13. **Constructors:** a class with fields must declare a constructor; a class
    with no fields may omit it (implicit public zero-arg constructor). Every
    field must be definitely assigned on all paths before the constructor
    returns.
14. **Expression statements:** expression statements must be call-like
    expressions (function, method, static, builtin or `Some` calls, or `new`
    expressions); a bare value expression (literal, identifier, operator
    expression, etc.) is an error. Assignments and `++`/`--` are separate
    statement forms. The parser treats `{` at statement position as a block,
    never an object literal.
15. **Static/instance namespaces:** static and instance methods may share a
    name. `Type.method(...)` resolves in the static namespace;
    `value.method(...)` resolves in the instance namespace. `static` cannot be
    combined with a receiver or `mut` sugar.
16. **Builtins:** `console.log(...)` and `panic(...)` resolve to builtins and
    cannot be shadowed by user declarations; `Some`/`None` are `Option`
    constructors.
17. **Borrows:** `ref`/`mut ref` fields, interface properties, array elements,
    generic arguments and variable annotations are forbidden; borrowed returns
    follow the elision rules in [memory.md](memory.md#lifetimes). Static
    methods follow the free-function elision rule (no receiver borrow).
18. **Move:** using a moved-from variable, field or element is a compile
    error; a moved-from value is not dropped. Generic arguments are inferred;
    no turbofish.
19. **Returns:** `return;` is valid only in `void` functions/methods; a
    non-`void` function/method must return a value of the declared type on
    every reachable path.
