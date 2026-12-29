package parser

import (
	"testing"

	"github.com/TSNLang/TSN/internal/ast"
	"github.com/TSNLang/TSN/internal/diag"
	"github.com/TSNLang/TSN/internal/lexer"
	"github.com/TSNLang/TSN/internal/token"
)

func parseSrc(t *testing.T, src string) (*ast.Program, []diag.Diagnostic) {
	t.Helper()
	toks, diags := lexer.Tokenize(src)
	if len(diags) != 0 {
		t.Fatalf("lexer errors: %v", diags)
	}
	return Parse(toks)
}

func TestParseProgram(t *testing.T) {
	src := `
function add(a: i32, b: i32): i32 {
    return a + b;
}

function main(): i32 {
    let x = add(1, 2);
    if (x > 0) {
        println(x);
    } else {
        return 1;
    }
    while (x < 10) {
        x = x + 1;
    }
    return 0;
}
`
	prog, diags := parseSrc(t, src)
	if len(diags) != 0 {
		t.Fatalf("unexpected parse errors: %v", diags)
	}
	if len(prog.Funcs) != 2 {
		t.Fatalf("got %d functions, want 2", len(prog.Funcs))
	}
	add := prog.Funcs[0]
	if add.Name != "add" || len(add.Params) != 2 || add.RetType != "i32" {
		t.Fatalf("unexpected add decl: %+v", add)
	}
	if add.Params[0].Name != "a" || add.Params[0].Type != "i32" {
		t.Fatalf("unexpected param: %+v", add.Params[0])
	}

	main := prog.Funcs[1]
	if len(main.Body.Stmts) != 4 {
		t.Fatalf("main body has %d stmts, want 4", len(main.Body.Stmts))
	}
	if _, ok := main.Body.Stmts[0].(*ast.LetStmt); !ok {
		t.Fatalf("stmt 0 is %T, want *ast.LetStmt", main.Body.Stmts[0])
	}
	ifStmt, ok := main.Body.Stmts[1].(*ast.IfStmt)
	if !ok {
		t.Fatalf("stmt 1 is %T, want *ast.IfStmt", main.Body.Stmts[1])
	}
	if _, ok := ifStmt.Else.(*ast.BlockStmt); !ok {
		t.Fatalf("if else is %T, want *ast.BlockStmt", ifStmt.Else)
	}
	if _, ok := main.Body.Stmts[2].(*ast.WhileStmt); !ok {
		t.Fatalf("stmt 2 is %T, want *ast.WhileStmt", main.Body.Stmts[2])
	}
	if _, ok := main.Body.Stmts[3].(*ast.ReturnStmt); !ok {
		t.Fatalf("stmt 3 is %T, want *ast.ReturnStmt", main.Body.Stmts[3])
	}
}

func TestParseElseIf(t *testing.T) {
	src := `
function main(): i32 {
    let x = 1;
    if (x == 1) {
        return 1;
    } else if (x == 2) {
        return 2;
    } else {
        return 3;
    }
}
`
	prog, diags := parseSrc(t, src)
	if len(diags) != 0 {
		t.Fatalf("unexpected errors: %v", diags)
	}
	ifStmt := prog.Funcs[0].Body.Stmts[1].(*ast.IfStmt)
	inner, ok := ifStmt.Else.(*ast.IfStmt)
	if !ok {
		t.Fatalf("else is %T, want *ast.IfStmt", ifStmt.Else)
	}
	if _, ok := inner.Else.(*ast.BlockStmt); !ok {
		t.Fatalf("nested else is %T, want *ast.BlockStmt", inner.Else)
	}
}

func TestParsePrecedence(t *testing.T) {
	src := `function main(): i32 { return 1 + 2 * 3; }`
	prog, diags := parseSrc(t, src)
	if len(diags) != 0 {
		t.Fatalf("unexpected errors: %v", diags)
	}
	ret := prog.Funcs[0].Body.Stmts[0].(*ast.ReturnStmt)
	bin, ok := ret.Value.(*ast.BinaryExpr)
	if !ok || bin.Op != token.Plus {
		t.Fatalf("top-level expr is %T, want + binary", ret.Value)
	}
	rhs, ok := bin.R.(*ast.BinaryExpr)
	if !ok || rhs.Op != token.Star {
		t.Fatalf("rhs is %T, want * binary", bin.R)
	}
}

func TestParseErrors(t *testing.T) {
	cases := []string{
		`function main(): i32 { let x = ; }`,
		`function main(): i32 { return 1; `,
		`let x = 1;`,
		`function main(): i32 { if x { return 1; } return 0; }`,
	}
	for _, src := range cases {
		prog, diags := parseSrc(t, src)
		if len(diags) == 0 || prog != nil {
			t.Errorf("source %q: got prog=%v diags=%v, want error", src, prog, diags)
		}
	}
}
