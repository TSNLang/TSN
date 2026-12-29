// Package parser builds an AST from a stream of TSN tokens.
package parser

import (
	"fmt"
	"strconv"

	"github.com/TSNLang/TSN/internal/ast"
	"github.com/TSNLang/TSN/internal/diag"
	"github.com/TSNLang/TSN/internal/token"
)

type parseAbort struct{}

type parser struct {
	toks []token.Token
	idx  int
	errs []diag.Diagnostic
}

// Parse parses tokens into a Program. On error it returns diagnostics instead of a program.
func Parse(toks []token.Token) (prog *ast.Program, errs []diag.Diagnostic) {
	p := &parser{toks: toks}
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(parseAbort); !ok {
				panic(r)
			}
			prog = nil
			errs = p.errs
		}
	}()
	prog = p.parseProgram()
	errs = p.errs
	return prog, errs
}

func (p *parser) cur() token.Token {
	if p.idx < len(p.toks) {
		return p.toks[p.idx]
	}
	if len(p.toks) > 0 {
		last := p.toks[len(p.toks)-1]
		return token.Token{Type: token.EOF, Pos: last.Pos}
	}
	return token.Token{Type: token.EOF}
}

func (p *parser) peek(offset int) token.Token {
	i := p.idx + offset
	if i >= 0 && i < len(p.toks) {
		return p.toks[i]
	}
	return token.Token{Type: token.EOF, Pos: p.cur().Pos}
}

func (p *parser) advance() token.Token {
	t := p.cur()
	if p.idx < len(p.toks) {
		p.idx++
	}
	return t
}

func (p *parser) failf(pos token.Pos, format string, args ...any) {
	p.errs = append(p.errs, diag.Diagnostic{Pos: pos, Msg: fmt.Sprintf(format, args...)})
	panic(parseAbort{})
}

func (p *parser) expect(t token.Type) token.Token {
	if p.cur().Type != t {
		p.failf(p.cur().Pos, "expected %s, got %s", t, p.cur().Type)
	}
	return p.advance()
}

func (p *parser) parseProgram() *ast.Program {
	prog := &ast.Program{}
	for p.cur().Type != token.EOF {
		if p.cur().Type != token.Function {
			p.failf(p.cur().Pos, "expected function declaration, got %s", p.cur().Type)
		}
		prog.Funcs = append(prog.Funcs, p.parseFunc())
	}
	return prog
}

func (p *parser) parseFunc() *ast.FuncDecl {
	pos := p.expect(token.Function).Pos
	name := p.expect(token.Ident).Literal
	p.expect(token.LParen)

	var params []ast.Param
	if p.cur().Type != token.RParen {
		for {
			nameTok := p.expect(token.Ident)
			p.expect(token.Colon)
			typeTok := p.expect(token.Ident)
			params = append(params, ast.Param{
				Name: nameTok.Literal,
				Type: typeTok.Literal,
				Pos:  nameTok.Pos,
			})
			if p.cur().Type != token.Comma {
				break
			}
			p.advance()
		}
	}
	p.expect(token.RParen)
	p.expect(token.Colon)
	retTok := p.expect(token.Ident)
	body := p.parseBlock()

	return &ast.FuncDecl{
		Name:    name,
		Params:  params,
		RetType: retTok.Literal,
		Body:    body,
		Pos:     pos,
	}
}

func (p *parser) parseBlock() *ast.BlockStmt {
	pos := p.expect(token.LBrace).Pos
	var stmts []ast.Stmt
	for p.cur().Type != token.RBrace && p.cur().Type != token.EOF {
		stmts = append(stmts, p.parseStmt())
	}
	p.expect(token.RBrace)
	return &ast.BlockStmt{Stmts: stmts, PosV: pos}
}

func (p *parser) parseStmt() ast.Stmt {
	tok := p.cur()
	switch tok.Type {
	case token.Let:
		p.advance()
		name := p.expect(token.Ident)
		typ := ""
		if p.cur().Type == token.Colon {
			p.advance()
			typ = p.expect(token.Ident).Literal
		}
		p.expect(token.Assign)
		init := p.parseExpr()
		p.expect(token.Semicolon)
		return &ast.LetStmt{Name: name.Literal, Type: typ, Init: init, PosV: tok.Pos}

	case token.If:
		return p.parseIf()

	case token.While:
		p.advance()
		p.expect(token.LParen)
		cond := p.parseExpr()
		p.expect(token.RParen)
		body := p.parseBlock()
		return &ast.WhileStmt{Cond: cond, Body: body, PosV: tok.Pos}

	case token.Return:
		p.advance()
		var val ast.Expr
		if p.cur().Type != token.Semicolon {
			val = p.parseExpr()
		}
		p.expect(token.Semicolon)
		return &ast.ReturnStmt{Value: val, PosV: tok.Pos}

	case token.LBrace:
		return p.parseBlock()

	case token.Ident:
		if p.peek(1).Type == token.Assign {
			name := p.advance()
			p.advance() // '='
			val := p.parseExpr()
			p.expect(token.Semicolon)
			return &ast.AssignStmt{Name: name.Literal, Value: val, PosV: name.Pos}
		}
	}

	expr := p.parseExpr()
	p.expect(token.Semicolon)
	return &ast.ExprStmt{X: expr, PosV: tok.Pos}
}

func (p *parser) parseIf() *ast.IfStmt {
	pos := p.expect(token.If).Pos
	p.expect(token.LParen)
	cond := p.parseExpr()
	p.expect(token.RParen)
	thenBlock := p.parseBlock()

	var elseStmt ast.Stmt
	if p.cur().Type == token.Else {
		p.advance()
		if p.cur().Type == token.If {
			elseStmt = p.parseIf()
		} else {
			elseStmt = p.parseBlock()
		}
	}
	return &ast.IfStmt{Cond: cond, Then: thenBlock, Else: elseStmt, PosV: pos}
}

func (p *parser) parseExpr() ast.Expr { return p.parseOr() }

func (p *parser) parseOr() ast.Expr {
	x := p.parseAnd()
	for p.cur().Type == token.Or {
		op := p.advance()
		y := p.parseAnd()
		x = &ast.BinaryExpr{Op: op.Type, L: x, R: y, PosV: op.Pos}
	}
	return x
}

func (p *parser) parseAnd() ast.Expr {
	x := p.parseEquality()
	for p.cur().Type == token.And {
		op := p.advance()
		y := p.parseEquality()
		x = &ast.BinaryExpr{Op: op.Type, L: x, R: y, PosV: op.Pos}
	}
	return x
}

func (p *parser) parseEquality() ast.Expr {
	x := p.parseComparison()
	for p.cur().Type == token.Eq || p.cur().Type == token.Neq {
		op := p.advance()
		y := p.parseComparison()
		x = &ast.BinaryExpr{Op: op.Type, L: x, R: y, PosV: op.Pos}
	}
	return x
}

func (p *parser) parseComparison() ast.Expr {
	x := p.parseAdd()
	for {
		t := p.cur().Type
		if t != token.Lt && t != token.Lte && t != token.Gt && t != token.Gte {
			break
		}
		op := p.advance()
		y := p.parseAdd()
		x = &ast.BinaryExpr{Op: op.Type, L: x, R: y, PosV: op.Pos}
	}
	return x
}

func (p *parser) parseAdd() ast.Expr {
	x := p.parseMul()
	for p.cur().Type == token.Plus || p.cur().Type == token.Minus {
		op := p.advance()
		y := p.parseMul()
		x = &ast.BinaryExpr{Op: op.Type, L: x, R: y, PosV: op.Pos}
	}
	return x
}

func (p *parser) parseMul() ast.Expr {
	x := p.parseUnary()
	for p.cur().Type == token.Star || p.cur().Type == token.Slash || p.cur().Type == token.Percent {
		op := p.advance()
		y := p.parseUnary()
		x = &ast.BinaryExpr{Op: op.Type, L: x, R: y, PosV: op.Pos}
	}
	return x
}

func (p *parser) parseUnary() ast.Expr {
	t := p.cur().Type
	if t == token.Minus || t == token.Bang {
		op := p.advance()
		x := p.parseUnary()
		return &ast.UnaryExpr{Op: op.Type, X: x, PosV: op.Pos}
	}
	return p.parsePrimary()
}

func (p *parser) parsePrimary() ast.Expr {
	tok := p.cur()
	switch tok.Type {
	case token.Int:
		p.advance()
		v, err := strconv.ParseInt(tok.Literal, 10, 64)
		if err != nil {
			p.failf(tok.Pos, "invalid integer literal %q", tok.Literal)
		}
		return &ast.IntLit{Value: v, PosV: tok.Pos}

	case token.True:
		p.advance()
		return &ast.BoolLit{Value: true, PosV: tok.Pos}

	case token.False:
		p.advance()
		return &ast.BoolLit{Value: false, PosV: tok.Pos}

	case token.Ident:
		p.advance()
		if p.cur().Type == token.LParen {
			p.advance()
			var args []ast.Expr
			if p.cur().Type != token.RParen {
				for {
					args = append(args, p.parseExpr())
					if p.cur().Type != token.Comma {
						break
					}
					p.advance()
				}
			}
			p.expect(token.RParen)
			return &ast.CallExpr{Name: tok.Literal, Args: args, PosV: tok.Pos}
		}
		return &ast.Ident{Name: tok.Literal, PosV: tok.Pos}

	case token.LParen:
		p.advance()
		x := p.parseExpr()
		p.expect(token.RParen)
		return x

	default:
		p.failf(tok.Pos, "unexpected token %s", tok.Type)
		return nil
	}
}
