# TSN Runtime and Builtins

Status: decided specification for the target runtime. The current v0.1
compiler snapshot does not link the runtime yet; M1 adds the minimal
`tsn_rt_panic` helper and M2 adds the full runtime library (see
[status.md](status.md)).

The v0.1 core backend compiles to C11. Runtime support for reference counting,
strings, arrays, bounds checks and `console.log` lives in a small C runtime
shipped with the compiler and linked into every produced executable.
Language-level semantics and formatting in this document (not just the C ABI)
are normative for every backend.

## Runtime library layout

```
runtime/
  include/tsn_rt.h    public C ABI used by generated code
  src/tsn_rt.c        reference counts, panic, IO/builtins
  src/tsn_string.c    string operations
  src/tsn_array.c     array operations
```

- `tsnc build` compiles the generated C file together with the runtime C files
  (`clang -std=c11 -O2`) into one executable.
- Generated code includes `tsn_rt.h` and calls the `tsn_rt_*` / `tsn_str_*` /
  `tsn_arr_*` functions. The runtime never depends on TSN compiler internals.
- The runtime uses the C heap (`malloc`/`realloc`/`free`). No GC.
- All runtime-allocated reference types start with a common header:

```c
typedef struct TsnHeader {
    size_t rc;   // strong reference count; 0 is never stored
} TsnHeader;

// Callback shapes used by array element tables and generated helpers.
typedef void (*TsnRetainFn)(void *elem_slot);
typedef void (*TsnDropFn)(void *elem_slot);
typedef void (*TsnCloneFn)(void *dst_slot, const void *src_slot);
typedef void (*TsnDestroyFn)(void *object);
```

- `tsn_rt_retain(void *p)` increments `rc`; `p` must be non-null. An `rc` of
  `SIZE_MAX` is the immutable-literal sentinel: retain is a no-op.
- `tsn_rt_release(void *p, TsnDestroyFn destroy)` decrements `rc` unless it is
  the `SIZE_MAX` sentinel (release is then a no-op); when a real count reaches
  zero it calls `destroy(p)`. `destroy` is always the concrete type's
  generated `tsn_destroy_<T>` helper (or a vtable drop slot for trait objects).
  That helper finalizes the object with `tsn_drop_<T>` (running a custom
  `drop(mut ref this)` first if present, then recursively dropping
  fields/elements), then frees the allocation. There is no plain `free(p)`
  fallback that skips child drops; a leaf type's helper simply frees the
  allocation after any custom destructor.
- Reference counts are non-atomic (`size_t`, plain increments) because safe
  TSN v0.1 is single-threaded.
- Null is never a valid reference-type value; generated code may assume
  non-null handles. Runtime functions abort on impossible/internal violations.

## Generated per-type helpers

Because generics are monomorphized ([oop.md](oop.md#generics-and-dispatch)),
the C backend emits per-type helpers next to the specialized code:

| Helper | Purpose |
| --- | --- |
| `tsn_drop_<T>(void *slot)` | Finalize a `T` in place: run custom `drop` first (for class/struct instances), then recursively drop fields/elements. Does not free the storage containing `T` itself. |
| `tsn_destroy_<T>(void *obj)` | Heap-object destructor for a reference-type allocation: call `tsn_drop_<T>` then free the allocation; passed as the release callback. |
| `tsn_clone_<T>(void *dst, const void *src)` | Deep clone (`clone()`/array clone) from `src` slot into `dst` slot, allocating a new reference-counted object when needed. |
| `tsn_retain_<T>(void *slot)` | Retain the reference handle in `slot` (no-op for value types). |
| `tsn_release_<T>(void *slot)` | Release the reference handle in `slot` (calls `tsn_destroy_<T>` when count hits 0). |

- Value types are passed/returned inline by value in C.
- Reference handles are a single pointer to a `TsnHeader`-prefixed allocation.
- Trait-object handles are a two-word struct `{ void *data; const TsnVTable *vt }`;
  `data` points to a `TsnHeader`-prefixed object; copying the handle retains
  `data` and copies `vt`; dropping releases `data` with `vt->drop` (a
  `TsnDestroyFn` slot). The vtable stores the concrete destroy helper, final
  method slots (including default methods/overrides), and property
  getter/setter slots (setter only for writable properties). Trait objects are
  not Clone in v0.1, so no clone slot is required.
- Class object layout: `TsnHeader`, then fields in declaration order (with
  normal C alignment/padding).
- `Option<T>` layout: a tag byte plus storage sized/aligned for `T`; dropping a
  present value drops `T`, and cloning an `Option<T>` clones the contained
  value when `T` is Clone.

## Reference counting details

- Copying a reference handle (assignment, pass by value, return, storing in a
  field/array) calls `retain`.
- Moving (`mov`, move receiver, move-out return) transfers the handle with no
  `retain`/`release`; the moved-from slot is not released and must not be used
  again.
- Overwriting a live slot evaluates the RHS first, then releases the old
  value, then stores the new value.
- Custom destructors (`drop(mut ref this)`) run once when `rc` hits zero,
  before automatic field drops. Destructors cannot resurrect the object.
- Cycles leak by design in v0.1; no cycle collector exists. `weak<T>` is
  planned for a later version and will use a second weak count in the header.
- If `malloc`/`realloc` fails, the runtime calls `tsn_rt_panic("out of
  memory")` (process abort). OOM is not recoverable in safe TSN v0.1.

## Strings

`string` is an **immutable**, UTF-8 encoded, reference-counted shared handle.

```c
typedef struct TsnString {
    TsnHeader header;   // rc (SIZE_MAX sentinel for literals)
    size_t len;         // byte length, excluding trailing NUL
    const char *data;   // len bytes + NUL terminator
} TsnString;
```

- Strings are immutable: no index assignment, no in-place mutation. Copying a
  `string` retains the handle; `s.clone()` is equivalent to a handle retain
  (no new buffer is observable).
- Every string is NUL-terminated for C interop, but all TSN operations use
  `len` (embedded NUL bytes from `\0` escapes are allowed and preserved).
- String literals are emitted as static constant `TsnString` descriptors with
  `rc = SIZE_MAX` and `data` pointing to static bytes; retain/release on the
  sentinel are no-ops, so literal strings never need freeing or runtime
  initialization. Owned strings allocate the descriptor and bytes in one
  allocation with `data` pointing just past the descriptor; release frees the
  allocation once (never `free(data)` separately).
- Runtime API:
  - `tsn_str_from_lit(const char *bytes, size_t len)` — wrap/point to a
    literal (compiler may emit static headers directly).
  - `tsn_str_new(const char *bytes, size_t len)` — allocate a new owned string.
  - `tsn_str_retain` / `tsn_str_release`.
  - `tsn_str_concat(a, b)` — `a + b` allocates a new string.
  - `tsn_str_eq(a, b)` — byte-wise content equality (`==`, `!=`).
  - `tsn_str_cmp(a, b)` — lexicographic byte compare (for future ordering).
- Built-in string operations in v0.1:
  - `+` concatenation, `==` / `!=` content equality.
  - `.length` property: `u64` byte length.
  - No indexing, slicing, interpolation, or formatting methods in v0.1.
- `console.log(s)` writes exactly `len` bytes followed by `\n`.

## Arrays

`T[]` is a **shared mutable**, growable, reference-counted array.

```c
typedef struct TsnArray {
    TsnHeader header;   // rc
    size_t len;         // number of initialized elements
    size_t cap;         // allocated element capacity
    size_t elem_size;   // sizeof(T)
    void  *data;        // contiguous elements (cap * elem_size)
    TsnRetainFn elem_retain; // per-element helpers supplied by generated code
    TsnDropFn   elem_drop;
    TsnCloneFn  elem_clone;
} TsnArray;
```

- Arrays are reference types: copying a handle shares the same array; the
  header is reference counted and freed when the last handle dies.
- Elements are stored contiguously, in order; `arr.length` is a `u64`.
- Arrays do not store per-element reference counts individually for value
  types; reference-type elements are stored as handles and retained/released
  via the element callbacks. The callbacks are the appropriate generated
  per-type helpers for `T`: for a reference-type `T`, `elem_retain` and
  `elem_drop` use the retain/release helpers (e.g. `tsn_retain_<T>` /
  `tsn_release_<T>`); for a non-Copy value `T`, retain is a no-op and drop
  runs `tsn_drop_<T>` in place. Element helpers are stored in the array so
  `tsn_arr_release` and `tsn_arr_clone` are type-erased-safe. When `T` is not
  Clone, `elem_clone` is null and `.clone()` on the array is statically
  rejected.
- `arr[i]` requires an unsigned integer index (`u8`..`u64`) or an integer
  literal inferred as `u64`; signed integer indices are compile errors. The
  index is zero-extended to `u64`, and `arr[i]` performs a runtime bounds check
  `0 <= i < len`; failure calls `tsn_rt_panic("index out of bounds")`. There is
  no `usize` type in TSN.
- `arr[i] = value` evaluates the array expression, index and RHS, bounds-checks,
  retains/clones the RHS as required, drops the old element, and stores the new
  one. A moved-from RHS is not dropped again.
- Runtime API:
  - `tsn_arr_new(elem_size, cap, elem_retain, elem_drop, elem_clone)` —
    allocate header/backing storage and store element helpers.
  - `tsn_arr_retain` / `tsn_arr_release` (release drops initialized elements
    via `elem_drop` before freeing).
  - `tsn_arr_check(arr, idx)` — bounds check helper returning `idx` or
    panicking.
  - `tsn_arr_get_ptr(arr, idx)` — pointer to element for generated inline
    access.
  - `tsn_arr_grow(arr)` — grow capacity for future `push`.
  - `tsn_arr_clone(arr)` — deep-clone a new array using `elem_clone`.
- v0.1 array operations: literals `[a, b, c]`, indexing, index assignment,
  `.length`, `.clone()` (whole-array deep clone when the element type is
  Clone). `push`/`pop`/slicing are deferred; the layout supports growth so
  they can be added without ABI breakage.

## Builtins

### `console.log(value): void`

Exactly one argument. Always writes a trailing `\n` to stdout.

| Argument type | Format |
| --- | --- |
| `i8`, `i16`, `i32`, `i64` | decimal signed, `printf` `%d`/`%lld` width-cast |
| `u8`, `u16`, `u32`, `u64` | decimal unsigned, `printf` `%u`/`%llu` width-cast |
| `f32`, `f64`, `number` | decimal shortest round-trip form (see below) |
| `bool` | `true` or `false` |
| `string` | exact bytes (`fwrite`), then `\n` |

- No arguments, multiple arguments, or any other type (arrays, classes,
  structs, interfaces, `Option`, `void`) are compile errors. There is no
  implicit `toString`.
- Integer formatting has no leading `+`, no separators, and `0` prints `0`.
- Float formatting is deterministic across all backends and locale-independent.
  Format the shortest decimal string that parses back to the same IEEE 754
  value in the argument's type (`f32` or `f64`):
  - use fixed decimal notation when `x == 0` or `1e-6 <= |x| < 1e21`, and
    scientific notation otherwise;
  - scientific notation uses lowercase `e`, an explicit exponent sign
    (`e+21`, `e-7`) and no leading zeros in the exponent;
  - integral finite values in fixed notation print without a trailing `.0`
    (`3.0` prints `3`);
  - negative zero prints `-0`, `NaN` prints `nan`, positive infinity prints
    `inf`, negative infinity prints `-inf`.
- The exact thresholds and notation above are part of the language spec, not
  backend-defined.
- `console.log` returns `void`.

### `panic(message: string)`

- Writes `panic: <message>\n` to stderr and aborts the process (`abort()`).
- Used by the runtime for bounds checks, allocation failure, and unreachable
  states. There is no unwinding; destructors do not run on panic.

### `Option<T>`

- Built-in inline value type with constructors `Some(value)` and `None`.
- `None` has no payload; its `T` is inferred from context.
- `Option<T>` is Copy when `T` is Copy; otherwise it moves by default. It is
  Clone when `T` is Clone (cloning the contained value).
- v0.1 supports construction, passing, storing, cloning when `T` is Clone, and
  `==`/`!=` when `T` supports equality; pattern matching/destructuring is
  deferred.
- Equality: `None == None` is `true`; `Some(a) == Some(b)` iff `a == b`;
  `Some(_) != None` and `None != Some(_)`; `Option` ordering (`<`, `>`, ...) is
  not defined in v0.1.
- Dropping `Some(v)` drops `v`; dropping `None` does nothing.

## Arithmetic and checks

- Signed integers use two's-complement wrapping arithmetic (no overflow trap);
  the C backend must avoid signed-overflow UB (e.g. compile with
  `-fwrapv` or use unsigned operations).
- Unsigned integers wrap modulo `2^N`. Unary `-` applies to signed integers and
  floats; applying unary `-` to an unsigned integer is a compile error.
- Integer division/modulo by zero calls `tsn_rt_panic("division by zero")`.
  Signed division/modulo overflow (`INT_MIN / -1`, `INT_MIN % -1`) also calls
  `tsn_rt_panic("division overflow")` to avoid C undefined behavior.
- Float operations follow IEEE 754 (`f32`/`f64`); no fast-math. `%` is defined
  only for integer operands in v0.1; float `%` is a compile error.
- Comparisons on floats follow IEEE 754 (`NaN != NaN`).
- Unary `!` is defined only for `bool`. Boolean `&&` and `||` short-circuit;
  operands must be `bool`.
- `==`/`!=` are defined for: integers of the same type, floats of the same
  type, `bool`, `string` (content equality), and `Option<T>` when `T` supports
  `==`/`!=`. Reference handles (classes, arrays, trait objects, interface
  object-literal handles) are **not** compared with `==` in v0.1 (compile
  error); use explicit field comparison or a method. Identity comparison is
  deferred.

## Build and ABI summary

- Generated C and runtime are C11, freestanding of any TSN runtime except libc.
- No exceptions, setjmp/longjmp or unwinding are used.
- Runtime object files are compiled once per build with the same target flags
  as the generated program.
- The runtime ABI is internal and may change between compiler versions; it is
  not a stable public FFI ABI yet.
