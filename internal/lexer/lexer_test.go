package lexer

import (
	"testing"

	"github.com/TSNLang/TSN/internal/token"
)

func TestTokenizeBasic(t *testing.T) {
	src := `// comment
function main(): i32 {
    let x: i32 = 1 + 2 * 3;
    /* block comment */
    if (x >= 7 && true) { return x; } else { return 0; }
}`
	toks, errs := Tokenize(src)
	if len(errs) != 0 {
		t.Fatalf("unexpected lexer errors: %v", errs)
	}
	want := []token.Type{
		token.Function, token.Ident, token.LParen, token.RParen, token.Colon, token.Ident,
		token.LBrace, token.Let, token.Ident, token.Colon, token.Ident, token.Assign,
		token.Int, token.Plus, token.Int, token.Star, token.Int, token.Semicolon,
		token.If, token.LParen, token.Ident, token.Gte, token.Int, token.And, token.True,
		token.RParen, token.LBrace, token.Return, token.Ident, token.Semicolon, token.RBrace,
		token.Else, token.LBrace, token.Return, token.Int, token.Semicolon, token.RBrace, token.RBrace,
		token.EOF,
	}
	if len(toks) != len(want) {
		t.Fatalf("got %d tokens, want %d\n%v", len(toks), len(want), toks)
	}
	for i, w := range want {
		if toks[i].Type != w {
			t.Fatalf("token %d: got %s, want %s", i, toks[i].Type, w)
		}
	}
	if toks[0].Pos.Line != 2 || toks[0].Pos.Col != 1 {
		t.Fatalf("first token pos = %+v, want line 2 col 1", toks[0].Pos)
	}
	if toks[0].Literal != "function" {
		t.Fatalf("first token literal = %q", toks[0].Literal)
	}
}

func TestTokenizeOperators(t *testing.T) {
	toks, errs := Tokenize("== != <= >= && || = ! < > &&")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	want := []token.Type{
		token.Eq, token.Neq, token.Lte, token.Gte, token.And, token.Or,
		token.Assign, token.Bang, token.Lt, token.Gt, token.And, token.EOF,
	}
	if len(toks) != len(want) {
		t.Fatalf("got %d tokens, want %d", len(toks), len(want))
	}
	for i, w := range want {
		if toks[i].Type != w {
			t.Fatalf("token %d: got %s, want %s", i, toks[i].Type, w)
		}
	}
}

func TestTokenizeErrors(t *testing.T) {
	_, errs := Tokenize("function main(): i32 { let x = @; }")
	if len(errs) == 0 {
		t.Fatal("expected error for unexpected character")
	}

	_, errs = Tokenize("/* never closed")
	if len(errs) == 0 {
		t.Fatal("expected error for unterminated block comment")
	}

	_, errs = Tokenize("a & b")
	if len(errs) == 0 {
		t.Fatal("expected error for single '&'")
	}
}
