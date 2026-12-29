// Package ast defines the syntax tree produced by the parser.
package ast

import (
	"github.com/TSNLang/TSN/internal/token"
)

type Program struct {
	Funcs []*FuncDecl
}

type Param struct {
	Name string
	Type string
	Pos  token.Pos
}

type FuncDecl struct {
	Name    string
	Params  []Param
	RetType string
	Body    *BlockStmt
	Pos     token.Pos
}

type Stmt interface {
	stmtNode()
	Pos() token.Pos
}

type BlockStmt struct {
	Stmts []Stmt
	PosV  token.Pos
}

func (*BlockStmt) stmtNode()        {}
func (b *BlockStmt) Pos() token.Pos { return b.PosV }

type LetStmt struct {
	Name string
	Type string // empty when inferred
	Init Expr
	PosV token.Pos
}

func (*LetStmt) stmtNode()        {}
func (s *LetStmt) Pos() token.Pos { return s.PosV }

type AssignStmt struct {
	Name  string
	Value Expr
	PosV  token.Pos
}

func (*AssignStmt) stmtNode()        {}
func (s *AssignStmt) Pos() token.Pos { return s.PosV }

type IfStmt struct {
	Cond Expr
	Then *BlockStmt
	Else Stmt // *BlockStmt or *IfStmt or nil
	PosV token.Pos
}

func (*IfStmt) stmtNode()        {}
func (s *IfStmt) Pos() token.Pos { return s.PosV }

type WhileStmt struct {
	Cond Expr
	Body *BlockStmt
	PosV token.Pos
}

func (*WhileStmt) stmtNode()        {}
func (s *WhileStmt) Pos() token.Pos { return s.PosV }

type ReturnStmt struct {
	Value Expr // nil when no value
	PosV  token.Pos
}

func (*ReturnStmt) stmtNode()        {}
func (s *ReturnStmt) Pos() token.Pos { return s.PosV }

type ExprStmt struct {
	X    Expr
	PosV token.Pos
}

func (*ExprStmt) stmtNode()        {}
func (s *ExprStmt) Pos() token.Pos { return s.PosV }

type Expr interface {
	exprNode()
	Pos() token.Pos
}

type IntLit struct {
	Value int64
	PosV  token.Pos
}

func (*IntLit) exprNode()        {}
func (e *IntLit) Pos() token.Pos { return e.PosV }

type BoolLit struct {
	Value bool
	PosV  token.Pos
}

func (*BoolLit) exprNode()        {}
func (e *BoolLit) Pos() token.Pos { return e.PosV }

type Ident struct {
	Name string
	PosV token.Pos
}

func (*Ident) exprNode()        {}
func (e *Ident) Pos() token.Pos { return e.PosV }

type UnaryExpr struct {
	Op   token.Type
	X    Expr
	PosV token.Pos
}

func (*UnaryExpr) exprNode()        {}
func (e *UnaryExpr) Pos() token.Pos { return e.PosV }

type BinaryExpr struct {
	Op   token.Type
	L    Expr
	R    Expr
	PosV token.Pos
}

func (*BinaryExpr) exprNode()        {}
func (e *BinaryExpr) Pos() token.Pos { return e.PosV }

type CallExpr struct {
	Name string
	Args []Expr
	PosV token.Pos
}

func (*CallExpr) exprNode()        {}
func (e *CallExpr) Pos() token.Pos { return e.PosV }
