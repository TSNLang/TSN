<div align="center">
  <img src="resources/logo.png" alt="TSN Logo" width="200"/>

  # TSN - TSN Standard Notation

  **A recursive acronym: TSN Standard Notation**
  *Bringing TypeScript-inspired syntax to Systems Programming*

  [![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)
  [![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20Linux-blue)](https://github.com/TSNLang/TSN)
  [![Version](https://img.shields.io/badge/version-0.1.0--indev-orange)](https://github.com/TSNLang/TSN)
  [![Go](https://img.shields.io/badge/implementation-Go-00ADD8?logo=go&logoColor=white)](https://go.dev)

  *Made with ❤️ in Ho Chi Minh City, Vietnam by [Sao Tin Developers](https://github.com/SaoTin)*
</div>

---

**TSN** is a systems programming language with TypeScript-inspired syntax, compiled
to native code. This repository is a clean rewrite (`v0.1.0`).

- Legacy implementation and history are preserved on the
  [`archive/v1-legacy`](https://github.com/TSNLang/TSN/tree/archive/v1-legacy)
  branch and old tags (`v0.37.0-fixed-point` … `v0.40.0`).
- `main` is the new implementation, written in **Go** with pluggable backends.

## 🔁 Rewrite History

- **rw1 — Deno + TypeScript:** abandoned. Deno's APIs were unstable and the
  project depended on them too heavily.
- **rw2 — Python:** abandoned. The source code quality was difficult to verify.
- **rw3 — Go (current):** restarted from scratch in Go — a real compiled
  language with simple, stable APIs and output we can compare directly.

## Status (v0.1.0)

Working end-to-end vertical slice:

- Lexer, recursive-descent parser, semantic analysis / type checker
- Typed IR shared by all backends
- Pluggable backend interface (`internal/backend`)
- Built-in backend `c`: emits C11 and builds an executable with `clang`
- CLI: `tsnc build`, `tsnc backends`, `tsnc version`

Language subset supported now:

- Functions (`function name(a: i32): i32 { ... }`), recursion
- Types: `i32`, `i64`, `bool`, `void` (plus integer/bool literals)
- `let` declarations (explicit type or inferred), assignment
- Blocks, `if` / `else if` / `else`, `while`, `return`
- Arithmetic, comparison, logical and unary operators
- Builtin `println(x)` for `i32`, `i64`, `bool`
- No scoping leaks: variables are block-scoped; shadowing in inner blocks allowed

Not yet implemented: `const`, `console.log`, the remaining `iN` types,
all `uN`/`fN` types and `number`, strings, structs/classes, arrays, generics,
casts, globals, modules/imports, closures, optimization passes, other
backends.

> Note: v0.1 uses the legacy `println` builtin and a reduced primitive set.
> The target language and the ordered compiler alignment plan are documented in
> [docs/status.md](docs/status.md).

## Documentation

- [docs/README.md](docs/README.md) — documentation index
- [docs/syntax.md](docs/syntax.md) — primitive types, `let`/`const`, parameter modes, member access, `console.log`
- [docs/grammar.md](docs/grammar.md) — formal EBNF grammar
- [docs/oop.md](docs/oop.md) — OOP design: class = struct + impl, interface = trait, supertraits, no implementation inheritance, object literals, generics and dispatch
- [docs/memory.md](docs/memory.md) — memory safety model (reference-counted handles, ownership, moves, borrowing, RAII, Copy/Clone/destructors)
- [docs/runtime.md](docs/runtime.md) — C runtime, strings, arrays, `console.log` overloads and formatting
- [docs/status.md](docs/status.md) — v0.1 compiler gaps and alignment milestones

## Requirements

- Go 1.23+
- `clang` in `PATH` (only needed to build executables with the `c` backend)

## Usage

```powershell
# Build the compiler
go build -o tsnc.exe ./cmd/tsnc

# Build and run an example
.\tsnc.exe build examples/hello.tsn -o hello.exe
.\hello.exe

# Emit C source only
.\tsnc.exe build examples/fib.tsn --emit -o fib.c

# List backends
.\tsnc.exe backends
```

Or without building the CLI:

```powershell
go run ./cmd/tsnc build examples/hello.tsn -o hello.exe
```

## Backends

Backends implement `backend.Backend` (`internal/backend/backend.go`):

```go
type Backend interface {
    Name() string
    Description() string
    ArtifactExt() string
    Emit(m *ir.Module) ([]byte, error)
    Build(m *ir.Module, output string) (string, error)
}
```

To add a target (e.g. LLVM IR, JVM bytecode, WASM), create a package under
`internal/backend/<name>`, call `backend.Register(...)` in `init()`, and import it
for side effects in `cmd/tsnc`. The shared typed IR lives in `internal/ir`.

## Project layout

```
cmd/tsnc/            CLI entry point
internal/token/      token kinds and positions
internal/lexer/      lexer
internal/ast/        syntax tree
internal/parser/     parser
internal/sema/       name resolution + type checker -> IR
internal/ir/         typed intermediate representation
internal/backend/    backend interface + registry
internal/backend/c/  C11 backend
internal/driver/     compile pipeline orchestration
examples/            sample TSN programs
```

## Tests

```powershell
go test ./...
go vet ./...
```

End-to-end tests build with `clang` and run the produced executable; they skip
automatically if `clang` is not available.

## License

Apache License 2.0 — see [LICENSE](LICENSE).

---

## 🌟 Inspired By

TSN stands on the shoulders of giants. We acknowledge these pioneering projects
that explored TypeScript-to-native compilation:

- **[TypeScriptCompiler](https://github.com/ASDAlexander77/TypeScriptCompiler)** by ASDAlexander77
- **[tsll](https://github.com/sbip-sg/tsll)** by SBIP-SG
- **[StaticScript](https://github.com/ovr/StaticScript)** by ovr
- **[llts](https://github.com/bherbruck/llts)** by bherbruck
- **[ts-llvm](https://github.com/emillaine/ts-llvm)** by emillaine

---

## 📞 Contact & Community

- **Primary Repository**: [TSNLang/TSN on GitHub](https://github.com/TSNLang/TSN)
- **Official Mirrors**: [TSNLang/TSN on GitLab](https://gitlab.com/TSNLang/TSN) is an official mirror/archive of the project
- **Organization**: [Sao Tin Developer](https://github.com/SaoTin)
- **Issues**: [Report bugs or request features](https://github.com/TSNLang/TSN/issues) on the primary GitHub repository only
- **Discussions**: [Join the conversation](https://github.com/TSNLang/TSN/discussions) on the primary GitHub repository only
- **Mirror Policy**: Please do not send issues, pull requests, or other contribution traffic to mirror repositories

---

<div align="center">

  **Made with ❤️ in Ho Chi Minh City, Vietnam**

  *Bringing TypeScript-inspired syntax to Systems Programming*

  ⭐ Star us on GitHub if you find TSN interesting!

  **Note**: TSN is inspired by TypeScript syntax but is an independent project not affiliated with or endorsed by Microsoft or the TypeScript team.

</div>
