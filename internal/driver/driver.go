// Package driver ties lexer, parser, sema and backends together.
package driver

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/TSNLang/TSN/internal/backend"
	"github.com/TSNLang/TSN/internal/diag"
	"github.com/TSNLang/TSN/internal/ir"
	"github.com/TSNLang/TSN/internal/lexer"
	"github.com/TSNLang/TSN/internal/parser"
	"github.com/TSNLang/TSN/internal/sema"
)

// DiagnosticsError wraps one or more diagnostics for a source file.
type DiagnosticsError struct {
	File  string
	Diags []diag.Diagnostic
}

func (e *DiagnosticsError) Error() string {
	lines := make([]string, 0, len(e.Diags))
	for _, d := range e.Diags {
		if d.Pos.Line > 0 {
			lines = append(lines, fmt.Sprintf("%s:%d:%d: error: %s", e.File, d.Pos.Line, d.Pos.Col, d.Msg))
		} else {
			lines = append(lines, fmt.Sprintf("%s: error: %s", e.File, d.Msg))
		}
	}
	return strings.Join(lines, "\n")
}

// Compile reads, parses and type-checks a TSN source file into typed IR.
func Compile(input string) (*ir.Module, error) {
	src, err := os.ReadFile(input)
	if err != nil {
		return nil, err
	}
	toks, diags := lexer.Tokenize(string(src))
	if len(diags) > 0 {
		return nil, &DiagnosticsError{File: input, Diags: diags}
	}
	prog, diags := parser.Parse(toks)
	if len(diags) > 0 {
		return nil, &DiagnosticsError{File: input, Diags: diags}
	}
	mod, diags := sema.Check(prog)
	if len(diags) > 0 {
		return nil, &DiagnosticsError{File: input, Diags: diags}
	}
	return mod, nil
}

// Options controls a driver run.
type Options struct {
	Backend  string // backend name; empty defaults to "c"
	Output   string // output path; empty derives from input and backend
	EmitOnly bool   // emit backend source instead of building an executable
}

// Run compiles input with the selected backend and returns the produced path.
func Run(input string, opts Options) (string, error) {
	mod, err := Compile(input)
	if err != nil {
		return "", err
	}
	name := opts.Backend
	if name == "" {
		name = "c"
	}
	b, ok := backend.Get(name)
	if !ok {
		return "", fmt.Errorf("unknown backend %q (available: %s)", name, strings.Join(backend.Names(), ", "))
	}

	base := strings.TrimSuffix(input, filepath.Ext(input))

	if opts.EmitOnly {
		out := opts.Output
		if out == "" {
			out = base + b.ArtifactExt()
		}
		src, err := b.Emit(mod)
		if err != nil {
			return "", err
		}
		if err := os.WriteFile(out, src, 0o644); err != nil {
			return "", err
		}
		return out, nil
	}

	out := opts.Output
	if out == "" {
		out = base
		if runtime.GOOS == "windows" {
			out += ".exe"
		}
	}
	return b.Build(mod, out)
}
