package sema

import (
	"strings"
	"testing"

	"github.com/TSNLang/TSN/internal/diag"
	"github.com/TSNLang/TSN/internal/ir"
	"github.com/TSNLang/TSN/internal/lexer"
	"github.com/TSNLang/TSN/internal/parser"
)

func check(t *testing.T, src string) (*ir.Module, []diag.Diagnostic) {
	t.Helper()
	toks, diags := lexer.Tokenize(src)
	if len(diags) != 0 {
		t.Fatalf("lexer errors: %v", diags)
	}
	prog, diags := parser.Parse(toks)
	if len(diags) != 0 {
		t.Fatalf("parser errors: %v", diags)
	}
	return Check(prog)
}

func TestCheckValid(t *testing.T) {
	src := `
function add(a: i64, b: i64): i64 {
    return a + b;
}

function main(): void {
    let x: i64 = add(1, 2);
    let flag = x > 1;
    if (flag && true) {
        println(x);
    } else {
        println(0);
    }
    while (x < 10) {
        x = x + 1;
    }
}
`
	mod, diags := check(t, src)
	if len(diags) != 0 {
		t.Fatalf("unexpected errors: %v", diags)
	}
	if len(mod.Funcs) != 2 {
		t.Fatalf("got %d functions, want 2", len(mod.Funcs))
	}
	if mod.Funcs[0].Ret != ir.I64 {
		t.Fatalf("add ret = %s, want i64", mod.Funcs[0].Ret)
	}
	if mod.Funcs[1].Ret != ir.Void {
		t.Fatalf("main ret = %s, want void", mod.Funcs[1].Ret)
	}
}

func TestCheckErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "missing main",
			src:  `function foo(): i32 { return 1; }`,
			want: "missing main",
		},
		{
			name: "bad main return",
			src:  `function main(): bool { return true; }`,
			want: "main function must return",
		},
		{
			name: "main with params",
			src:  `function main(a: i32): i32 { return a; }`,
			want: "main function must not take parameters",
		},
		{
			name: "unknown type",
			src:  `function main(): i32 { let x: f32 = 1; return 0; }`,
			want: "unknown type",
		},
		{
			name: "let type mismatch",
			src:  `function main(): i32 { let x: i32 = true; return 0; }`,
			want: "expected i32",
		},
		{
			name: "undefined variable",
			src:  `function main(): i32 { return x; }`,
			want: "undefined variable",
		},
		{
			name: "assign type mismatch",
			src:  `function main(): i32 { let x: i32 = 1; x = true; return 0; }`,
			want: "expected i32",
		},
		{
			name: "non-bool condition",
			src:  `function main(): i32 { if (1) { return 0; } return 1; }`,
			want: "expected bool",
		},
		{
			name: "wrong arity",
			src:  `function f(a: i32): i32 { return a; } function main(): i32 { return f(); }`,
			want: "expects 1 argument",
		},
		{
			name: "wrong arg type",
			src:  `function f(a: i32): i32 { return a; } function main(): i32 { return f(true); }`,
			want: "expected i32",
		},
		{
			name: "missing return value",
			src:  `function main(): i32 { return; }`,
			want: "missing return value",
		},
		{
			name: "return type mismatch",
			src:  `function main(): i32 { return true; }`,
			want: "expected i32",
		},
		{
			name: "undefined function",
			src:  `function main(): i32 { return nope(); }`,
			want: "undefined function",
		},
		{
			name: "duplicate function",
			src:  `function f(): i32 { return 1; } function f(): i32 { return 2; } function main(): i32 { return 0; }`,
			want: "duplicate function",
		},
		{
			name: "int out of range",
			src:  `function main(): i32 { let x: i32 = 3000000000; return 0; }`,
			want: "out of range",
		},
		{
			name: "redeclaration",
			src:  `function main(): i32 { let x = 1; let x = 2; return 0; }`,
			want: "redeclaration",
		},
		{
			name: "unused expression statement",
			src:  `function main(): i32 { 1 + 2; return 0; }`,
			want: "must be a function call",
		},
		{
			name: "void used as value",
			src:  `function main(): i32 { let x = println(1); return 0; }`,
			want: "void",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, diags := check(t, tc.src)
			if len(diags) == 0 {
				t.Fatalf("expected error containing %q, got none", tc.want)
			}
			var all []string
			for _, d := range diags {
				all = append(all, d.Msg)
			}
			joined := strings.Join(all, "\n")
			if !strings.Contains(joined, tc.want) {
				t.Fatalf("errors %q do not contain %q", joined, tc.want)
			}
		})
	}
}

func TestScoping(t *testing.T) {
	src := `
function main(): i32 {
    let x = 1;
    {
        let x = 2;
        println(x);
    }
    println(x);
    return 0;
}
`
	_, diags := check(t, src)
	if len(diags) != 0 {
		t.Fatalf("unexpected errors: %v", diags)
	}

	bad := `
function main(): i32 {
    {
        let y = 2;
    }
    return y;
}
`
	_, diags = check(t, bad)
	if len(diags) == 0 {
		t.Fatal("expected out-of-scope error")
	}
}
