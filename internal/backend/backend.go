// Package backend defines the pluggable code-generation backend interface.
//
// A backend lowers typed IR to a target artifact. New targets (LLVM IR, JVM
// bytecode, WASM, ...) are added by implementing Backend and registering it.
package backend

import (
	"fmt"
	"sort"
	"sync"

	"github.com/TSNLang/TSN/internal/ir"
)

// Backend is a code-generation target.
type Backend interface {
	// Name is the unique backend identifier used with --backend.
	Name() string
	// Description is a short human-readable summary shown by `tsnc backends`.
	Description() string
	// ArtifactExt is the file extension for emitted source (e.g. ".c", ".ll", ".class").
	ArtifactExt() string
	// Emit lowers the module to backend source/bytecode without building an executable.
	Emit(m *ir.Module) ([]byte, error)
	// Build produces a runnable artifact at output and returns the actual path written.
	Build(m *ir.Module, output string) (string, error)
}

var (
	mu       sync.RWMutex
	registry = map[string]Backend{}
)

// Register adds a backend to the global registry. It panics on duplicate names.
func Register(b Backend) {
	mu.Lock()
	defer mu.Unlock()
	name := b.Name()
	if _, exists := registry[name]; exists {
		panic(fmt.Sprintf("backend %q already registered", name))
	}
	registry[name] = b
}

// Get looks up a backend by name.
func Get(name string) (Backend, bool) {
	mu.RLock()
	defer mu.RUnlock()
	b, ok := registry[name]
	return b, ok
}

// Names returns the sorted list of registered backend names.
func Names() []string {
	mu.RLock()
	defer mu.RUnlock()
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// All returns all registered backends sorted by name.
func All() []Backend {
	mu.RLock()
	defer mu.RUnlock()
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]Backend, 0, len(names))
	for _, name := range names {
		out = append(out, registry[name])
	}
	return out
}
