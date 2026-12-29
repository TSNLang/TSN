package cgen

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TSNLang/TSN/internal/ir"
	"github.com/TSNLang/TSN/internal/lexer"
	"github.com/TSNLang/TSN/internal/parser"
	"github.com/TSNLang/TSN/internal/sema"
)

func compileIR(t *testing.T, src string) *ir.Module {
	t.Helper()
	toks, diags := lexer.Tokenize(src)
	if len(diags) != 0 {
		t.Fatalf("lexer errors: %v", diags)
	}
	prog, diags := parser.Parse(toks)
	if len(diags) != 0 {
		t.Fatalf("parser errors: %v", diags)
	}
	mod, diags := sema.Check(prog)
	if len(diags) != 0 {
		t.Fatalf("sema errors: %v", diags)
	}
	return mod
}

func TestEmitC(t *testing.T) {
	src := `
function add(a: i32, b: i32): i32 {
    return a + b;
}

function main(): i32 {
    let x: i32 = add(20, 22);
    println(x);
    return 0;
}
`
	mod := compileIR(t, src)
	out, err := (Backend{}).Emit(mod)
	if err != nil {
		t.Fatalf("Emit failed: %v", err)
	}
	got := string(out)
	for _, want := range []string{
		"#include <stdint.h>",
		"static int32_t tsn_fn_add(int32_t tsn_v0, int32_t tsn_v1);",
		"return ((tsn_v0) + (tsn_v1));",
		"printf(\"%d\\n\", (int)(tsn_v0))",
		"int main(void)",
		"return (int)tsn_fn_main();",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("emitted C missing %q\n---\n%s", want, got)
		}
	}
}

func TestBuildAndRun(t *testing.T) {
	if _, err := exec.LookPath("clang"); err != nil {
		t.Skip("clang not found in PATH")
	}

	src := `
function add(a: i32, b: i32): i32 {
    return a + b;
}

function main(): i32 {
    let x: i32 = add(20, 22);
    println(x);
    println(true && (x > 40));
    let i: i32 = 0;
    while (i < 3) {
        println(i);
        i = i + 1;
    }
    if (x == 42) {
        return 7;
    } else {
        return 1;
    }
}
`
	mod := compileIR(t, src)
	outPath := filepath.Join(t.TempDir(), "program")
	actual, err := (Backend{}).Build(mod, outPath)
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	cmd := exec.Command(actual)
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 7 {
			t.Fatalf("program exited unexpectedly: %v\noutput:\n%s", err, out)
		}
	}
	got := strings.ReplaceAll(string(out), "\r\n", "\n")
	want := "42\ntrue\n0\n1\n2\n"
	if got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}

func TestBuildInt64AndVoidMain(t *testing.T) {
	if _, err := exec.LookPath("clang"); err != nil {
		t.Skip("clang not found in PATH")
	}

	src := `
function square(n: i64): i64 {
    return n * n;
}

function main(): void {
    println(square(10));
    println(-5);
}
`
	mod := compileIR(t, src)
	actual, err := (Backend{}).Build(mod, filepath.Join(t.TempDir(), "program"))
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}
	out, err := exec.Command(actual).Output()
	if err != nil {
		t.Fatalf("run failed: %v", err)
	}
	got := strings.ReplaceAll(string(out), "\r\n", "\n")
	if got != "100\n-5\n" {
		t.Fatalf("stdout = %q, want %q", got, "100\n-5\n")
	}
}
