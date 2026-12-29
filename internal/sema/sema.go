// Package sema performs name resolution and type checking, producing typed IR.
package sema

import (
	"fmt"
	"math"

	"github.com/TSNLang/TSN/internal/ast"
	"github.com/TSNLang/TSN/internal/diag"
	"github.com/TSNLang/TSN/internal/ir"
	"github.com/TSNLang/TSN/internal/token"
)

type varInfo struct {
	slot int
	typ  ir.Type
}

type scope struct {
	parent *scope
	vars   map[string]varInfo
}

func newScope(parent *scope) *scope {
	return &scope{parent: parent, vars: map[string]varInfo{}}
}

func (s *scope) lookup(name string) (varInfo, bool) {
	for cur := s; cur != nil; cur = cur.parent {
		if v, ok := cur.vars[name]; ok {
			return v, true
		}
	}
	return varInfo{}, false
}

type funcSig struct {
	params []ir.Type
	ret    ir.Type
	pos    token.Pos
}

type checker struct {
	sigs   map[*ast.FuncDecl]*funcSig
	byName map[string]*funcSig
	module *ir.Module
	errs   []diag.Diagnostic
	cur    *ir.Func
	scope  *scope
	ret    ir.Type
}

// Check type-checks prog and lowers it to typed IR.
func Check(prog *ast.Program) (*ir.Module, []diag.Diagnostic) {
	c := &checker{
		sigs:   map[*ast.FuncDecl]*funcSig{},
		byName: map[string]*funcSig{},
		module: &ir.Module{},
	}

	hasMain := false
	var mainSig *funcSig

	for _, f := range prog.Funcs {
		if f.Name == "main" {
			hasMain = true
		}
		if f.Name == "println" {
			c.errorf(f.Pos, "cannot redefine builtin %q", f.Name)
			continue
		}
		if _, exists := c.byName[f.Name]; exists {
			c.errorf(f.Pos, "duplicate function %q", f.Name)
			continue
		}

		ok := true
		params := make([]ir.Type, 0, len(f.Params))
		seen := map[string]bool{}
		for _, p := range f.Params {
			if seen[p.Name] {
				c.errorf(p.Pos, "duplicate parameter %q", p.Name)
				ok = false
			}
			seen[p.Name] = true
			t := resolveType(p.Type)
			if t == ir.Invalid {
				c.errorf(p.Pos, "unknown type %q", p.Type)
				ok = false
			}
			params = append(params, t)
		}
		ret := resolveType(f.RetType)
		if ret == ir.Invalid {
			c.errorf(f.Pos, "unknown return type %q", f.RetType)
			ok = false
		}
		if !ok {
			continue
		}

		sig := &funcSig{params: params, ret: ret, pos: f.Pos}
		c.sigs[f] = sig
		c.byName[f.Name] = sig
		if f.Name == "main" {
			mainSig = sig
		}
	}

	if !hasMain {
		c.errorf(token.Pos{Line: 1, Col: 1}, "missing main function")
	} else if mainSig != nil {
		if len(mainSig.params) != 0 {
			c.errorf(mainSig.pos, "main function must not take parameters")
		}
		if mainSig.ret != ir.I32 && mainSig.ret != ir.Void {
			c.errorf(mainSig.pos, "main function must return i32 or void, got %s", mainSig.ret)
		}
	}

	for _, f := range prog.Funcs {
		sig, ok := c.sigs[f]
		if !ok {
			continue
		}
		c.checkFunc(f, sig)
	}

	return c.module, c.errs
}

func (c *checker) errorf(pos token.Pos, format string, args ...any) {
	c.errs = append(c.errs, diag.Diagnostic{Pos: pos, Msg: fmt.Sprintf(format, args...)})
}

func (c *checker) pushScope() {
	c.scope = newScope(c.scope)
}

func (c *checker) popScope() {
	c.scope = c.scope.parent
}

func (c *checker) checkFunc(f *ast.FuncDecl, sig *funcSig) {
	fn := &ir.Func{Name: f.Name, Ret: sig.ret, Pos: f.Pos}
	c.cur = fn
	c.ret = sig.ret
	c.scope = newScope(nil)

	for i, p := range f.Params {
		slot := fn.Slots
		fn.Slots++
		fn.Params = append(fn.Params, ir.Param{Name: p.Name, Type: sig.params[i], Slot: slot})
		c.scope.vars[p.Name] = varInfo{slot: slot, typ: sig.params[i]}
	}

	body := &ir.Block{}
	for _, st := range f.Body.Stmts {
		body.Stmts = append(body.Stmts, c.checkStmt(st))
	}
	fn.Body = body
	c.module.Funcs = append(c.module.Funcs, fn)
}

// checkBlockStmt checks a block statement, which introduces a new scope.
func (c *checker) checkBlockStmt(b *ast.BlockStmt) *ir.Block {
	c.pushScope()
	defer c.popScope()
	block := &ir.Block{}
	for _, st := range b.Stmts {
		block.Stmts = append(block.Stmts, c.checkStmt(st))
	}
	return block
}

func (c *checker) checkBlock(b *ast.BlockStmt) *ir.Block {
	return c.checkBlockStmt(b)
}

func (c *checker) checkStmt(s ast.Stmt) ir.Stmt {
	switch n := s.(type) {
	case *ast.BlockStmt:
		return c.checkBlockStmt(n)

	case *ast.LetStmt:
		if _, exists := c.scope.vars[n.Name]; exists {
			c.errorf(n.PosV, "redeclaration of %q", n.Name)
		}
		hasAnno := n.Type != ""
		declared := ir.Invalid
		if hasAnno {
			declared = resolveType(n.Type)
			if declared == ir.Invalid {
				c.errorf(n.PosV, "unknown type %q", n.Type)
			}
			if declared == ir.Void {
				c.errorf(n.PosV, "variable cannot have type void")
				declared = ir.Invalid
			}
		}
		expected := ir.Invalid
		if hasAnno && declared != ir.Invalid {
			expected = declared
		}
		init, typ := c.checkExpr(n.Init, expected)
		if typ != ir.Invalid {
			if typ == ir.Void {
				c.errorf(n.Init.Pos(), "cannot initialize variable with void expression")
				typ = ir.I32
			}
			if hasAnno && declared != ir.Invalid && typ != declared {
				c.errorf(n.Init.Pos(), "type mismatch: variable %q has type %s, initializer is %s", n.Name, declared, typ)
			}
		}
		if typ == ir.Invalid {
			typ = ir.I32
		}
		if declared != ir.Invalid {
			typ = declared
		}
		slot := c.cur.Slots
		c.cur.Slots++
		c.scope.vars[n.Name] = varInfo{slot: slot, typ: typ}
		return &ir.LetStmt{Slot: slot, Name: n.Name, Type: typ, Init: init}

	case *ast.AssignStmt:
		v, ok := c.scope.lookup(n.Name)
		if !ok {
			c.errorf(n.PosV, "undefined variable %q", n.Name)
			c.checkExpr(n.Value, ir.Invalid)
			return &ir.AssignStmt{Name: n.Name}
		}
		val, typ := c.checkExpr(n.Value, v.typ)
		if typ != ir.Invalid && typ != v.typ {
			c.errorf(n.Value.Pos(), "cannot assign %s to variable %q of type %s", typ, n.Name, v.typ)
		}
		return &ir.AssignStmt{Slot: v.slot, Name: n.Name, Type: v.typ, Value: val}

	case *ast.IfStmt:
		cond, ct := c.checkExpr(n.Cond, ir.Bool)
		if ct != ir.Invalid && ct != ir.Bool {
			c.errorf(n.Cond.Pos(), "condition must be bool, got %s", ct)
		}
		thenBlk := c.checkBlock(n.Then)
		var elseBlk *ir.Block
		if n.Else != nil {
			switch e := n.Else.(type) {
			case *ast.BlockStmt:
				elseBlk = c.checkBlock(e)
			case *ast.IfStmt:
				c.pushScope()
				st := c.checkStmt(e)
				c.popScope()
				elseBlk = &ir.Block{Stmts: []ir.Stmt{st}}
			}
		}
		return &ir.IfStmt{Cond: cond, Then: thenBlk, Else: elseBlk}

	case *ast.WhileStmt:
		cond, ct := c.checkExpr(n.Cond, ir.Bool)
		if ct != ir.Invalid && ct != ir.Bool {
			c.errorf(n.Cond.Pos(), "condition must be bool, got %s", ct)
		}
		body := c.checkBlock(n.Body)
		return &ir.WhileStmt{Cond: cond, Body: body}

	case *ast.ReturnStmt:
		if c.ret == ir.Void {
			if n.Value != nil {
				c.errorf(n.PosV, "void function cannot return a value")
				c.checkExpr(n.Value, ir.Invalid)
			}
			return &ir.ReturnStmt{}
		}
		if n.Value == nil {
			c.errorf(n.PosV, "missing return value (expected %s)", c.ret)
			return &ir.ReturnStmt{}
		}
		val, vt := c.checkExpr(n.Value, c.ret)
		if vt != ir.Invalid && vt != c.ret {
			c.errorf(n.Value.Pos(), "return type mismatch: expected %s, got %s", c.ret, vt)
		}
		return &ir.ReturnStmt{Value: val}

	case *ast.ExprStmt:
		if _, ok := n.X.(*ast.CallExpr); !ok {
			c.errorf(n.PosV, "expression statement must be a function call")
			c.checkExpr(n.X, ir.Invalid)
			return &ir.ExprStmt{}
		}
		x, _ := c.checkExpr(n.X, ir.Invalid)
		return &ir.ExprStmt{X: x}
	}
	return nil
}

func (c *checker) checkExpr(e ast.Expr, expected ir.Type) (ir.Expr, ir.Type) {
	switch n := e.(type) {
	case *ast.IntLit:
		if expected != ir.Invalid && !expected.IsInt() {
			c.errorf(n.PosV, "expected %s, got integer", expected)
			return nil, ir.Invalid
		}
		target := ir.I32
		if expected.IsInt() {
			target = expected
		}
		if !inRange(n.Value, target) {
			c.errorf(n.PosV, "integer literal %d out of range for %s", n.Value, target)
			return nil, ir.Invalid
		}
		return &ir.IntLit{Value: n.Value, Typ: target}, target

	case *ast.BoolLit:
		if expected != ir.Invalid && expected != ir.Bool {
			c.errorf(n.PosV, "expected %s, got bool", expected)
			return nil, ir.Invalid
		}
		return &ir.BoolLit{Value: n.Value}, ir.Bool

	case *ast.Ident:
		v, ok := c.scope.lookup(n.Name)
		if !ok {
			c.errorf(n.PosV, "undefined variable %q", n.Name)
			return nil, ir.Invalid
		}
		if expected != ir.Invalid && v.typ != expected {
			c.errorf(n.PosV, "type mismatch: expected %s, got %s", expected, v.typ)
			return nil, ir.Invalid
		}
		return &ir.Ident{Slot: v.slot, Name: n.Name, Typ: v.typ}, v.typ

	case *ast.UnaryExpr:
		switch n.Op {
		case token.Minus:
			if lit, ok := n.X.(*ast.IntLit); ok {
				if expected != ir.Invalid && !expected.IsInt() {
					c.errorf(n.PosV, "expected %s, got integer", expected)
					return nil, ir.Invalid
				}
				target := ir.I32
				if expected.IsInt() {
					target = expected
				}
				v := -lit.Value
				if !inRange(v, target) {
					c.errorf(n.PosV, "integer literal %d out of range for %s", v, target)
					return nil, ir.Invalid
				}
				return &ir.IntLit{Value: v, Typ: target}, target
			}
			argExpected := ir.Invalid
			if expected.IsInt() {
				argExpected = expected
			}
			x, t := c.checkExpr(n.X, argExpected)
			if t == ir.Invalid {
				return nil, ir.Invalid
			}
			if !t.IsInt() {
				c.errorf(n.PosV, "unary '-' requires integer operand, got %s", t)
				return nil, ir.Invalid
			}
			if expected != ir.Invalid && !expected.IsInt() {
				c.errorf(n.PosV, "expected %s, got %s", expected, t)
				return nil, ir.Invalid
			}
			if expected.IsInt() && t != expected {
				c.errorf(n.PosV, "type mismatch: expected %s, got %s", expected, t)
				return nil, ir.Invalid
			}
			return &ir.Unary{Op: token.Minus, X: x, Typ: t}, t

		case token.Bang:
			if expected != ir.Invalid && expected != ir.Bool {
				c.errorf(n.PosV, "expected %s, got bool", expected)
				return nil, ir.Invalid
			}
			x, t := c.checkExpr(n.X, ir.Bool)
			if t == ir.Invalid {
				return nil, ir.Invalid
			}
			if t != ir.Bool {
				c.errorf(n.PosV, "unary '!' requires bool operand, got %s", t)
				return nil, ir.Invalid
			}
			return &ir.Unary{Op: token.Bang, X: x, Typ: ir.Bool}, ir.Bool
		}
		c.errorf(n.PosV, "unsupported unary operator %s", n.Op)
		return nil, ir.Invalid

	case *ast.BinaryExpr:
		switch n.Op {
		case token.And, token.Or:
			if expected != ir.Invalid && expected != ir.Bool {
				c.errorf(n.PosV, "expected %s, got bool", expected)
				return nil, ir.Invalid
			}
			l, lt := c.checkExpr(n.L, ir.Bool)
			r, rt := c.checkExpr(n.R, ir.Bool)
			if lt != ir.Invalid && lt != ir.Bool {
				c.errorf(n.L.Pos(), "operator %s requires bool operands, got %s", n.Op, lt)
			}
			if rt != ir.Invalid && rt != ir.Bool {
				c.errorf(n.R.Pos(), "operator %s requires bool operands, got %s", n.Op, rt)
			}
			if lt == ir.Invalid || rt == ir.Invalid || lt != ir.Bool || rt != ir.Bool {
				return nil, ir.Invalid
			}
			return &ir.Binary{Op: n.Op, L: l, R: r, Typ: ir.Bool}, ir.Bool

		case token.Plus, token.Minus, token.Star, token.Slash, token.Percent:
			if expected != ir.Invalid && !expected.IsInt() {
				c.errorf(n.PosV, "expected %s, got integer expression", expected)
				return nil, ir.Invalid
			}
			l, lt := c.checkOperand(n.L, expected)
			r, rt := c.checkOperand(n.R, expected)
			if lt == ir.Invalid || rt == ir.Invalid {
				return nil, ir.Invalid
			}
			if !lt.IsInt() || !rt.IsInt() {
				c.errorf(n.PosV, "operator %s requires integer operands, got %s and %s", n.Op, lt, rt)
				return nil, ir.Invalid
			}
			result := wider(lt, rt)
			if expected != ir.Invalid && result != expected {
				c.errorf(n.PosV, "type mismatch: expected %s, got %s", expected, result)
				return nil, ir.Invalid
			}
			return &ir.Binary{Op: n.Op, L: l, R: r, Typ: result}, result

		default:
			if expected != ir.Invalid && expected != ir.Bool {
				c.errorf(n.PosV, "expected %s, got bool", expected)
				return nil, ir.Invalid
			}
			l, lt := c.checkExpr(n.L, ir.Invalid)
			r, rt := c.checkExpr(n.R, ir.Invalid)
			if lt == ir.Invalid || rt == ir.Invalid {
				return nil, ir.Invalid
			}
			switch {
			case lt.IsInt() && rt.IsInt():
			case (n.Op == token.Eq || n.Op == token.Neq) && lt == ir.Bool && rt == ir.Bool:
			default:
				c.errorf(n.PosV, "invalid operands for %s: %s and %s", n.Op, lt, rt)
				return nil, ir.Invalid
			}
			return &ir.Binary{Op: n.Op, L: l, R: r, Typ: ir.Bool}, ir.Bool
		}

	case *ast.CallExpr:
		if n.Name == "println" {
			if expected != ir.Invalid {
				c.errorf(n.PosV, "println returns void and cannot be used as a value")
				return nil, ir.Invalid
			}
			if len(n.Args) != 1 {
				c.errorf(n.PosV, "println expects 1 argument, got %d", len(n.Args))
				for _, a := range n.Args {
					c.checkExpr(a, ir.Invalid)
				}
				return nil, ir.Void
			}
			a, t := c.checkExpr(n.Args[0], ir.Invalid)
			if t != ir.Invalid && !t.IsInt() && t != ir.Bool {
				c.errorf(n.Args[0].Pos(), "println expects integer or bool, got %s", t)
				return nil, ir.Void
			}
			if a == nil {
				return nil, ir.Void
			}
			return &ir.Call{Name: "println", Args: []ir.Expr{a}, Typ: ir.Void}, ir.Void
		}

		sig, ok := c.byName[n.Name]
		if !ok {
			c.errorf(n.PosV, "undefined function %q", n.Name)
			for _, a := range n.Args {
				c.checkExpr(a, ir.Invalid)
			}
			return nil, ir.Invalid
		}
		if len(n.Args) != len(sig.params) {
			c.errorf(n.PosV, "%s expects %d argument(s), got %d", n.Name, len(sig.params), len(n.Args))
			for _, a := range n.Args {
				c.checkExpr(a, ir.Invalid)
			}
			return nil, ir.Invalid
		}
		args := make([]ir.Expr, 0, len(n.Args))
		for i, a := range n.Args {
			ax, at := c.checkExpr(a, sig.params[i])
			if at != ir.Invalid && at != sig.params[i] {
				c.errorf(a.Pos(), "argument %d of %s: expected %s, got %s", i+1, n.Name, sig.params[i], at)
			}
			args = append(args, ax)
		}
		if sig.ret == ir.Void {
			if expected != ir.Invalid {
				c.errorf(n.PosV, "function %s returns void and cannot be used as a value", n.Name)
				return nil, ir.Void
			}
		} else if expected != ir.Invalid && sig.ret != expected {
			c.errorf(n.PosV, "type mismatch: expected %s, got %s", expected, sig.ret)
			return nil, ir.Invalid
		}
		return &ir.Call{Name: n.Name, Args: args, Typ: sig.ret}, sig.ret
	}

	c.errorf(e.Pos(), "unsupported expression")
	return nil, ir.Invalid
}

func (c *checker) checkOperand(e ast.Expr, expected ir.Type) (ir.Expr, ir.Type) {
	if expected.IsInt() && isIntLiteral(e) {
		return c.checkExpr(e, expected)
	}
	return c.checkExpr(e, ir.Invalid)
}

func isIntLiteral(e ast.Expr) bool {
	switch n := e.(type) {
	case *ast.IntLit:
		return true
	case *ast.UnaryExpr:
		if n.Op == token.Minus {
			_, ok := n.X.(*ast.IntLit)
			return ok
		}
	}
	return false
}

func resolveType(name string) ir.Type {
	switch name {
	case "i32":
		return ir.I32
	case "i64":
		return ir.I64
	case "bool":
		return ir.Bool
	case "void":
		return ir.Void
	default:
		return ir.Invalid
	}
}

func inRange(v int64, t ir.Type) bool {
	if t == ir.I32 {
		return v >= math.MinInt32 && v <= math.MaxInt32
	}
	return true
}

func wider(a, b ir.Type) ir.Type {
	if a == ir.I64 || b == ir.I64 {
		return ir.I64
	}
	return ir.I32
}
