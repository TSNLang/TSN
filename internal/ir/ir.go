// Package ir defines the typed intermediate representation shared by all backends.
package ir

import (
	"github.com/TSNLang/TSN/internal/token"
)

// Type is a TSN type after semantic analysis.
type Type int

const (
	Invalid Type = iota
	I32
	I64
	Bool
	Void
)

func (t Type) String() string {
	switch t {
	case I32:
		return "i32"
	case I64:
		return "i64"
	case Bool:
		return "bool"
	case Void:
		return "void"
	default:
		return "invalid"
	}
}

// IsInt reports whether t is an integer type.
func (t Type) IsInt() bool { return t == I32 || t == I64 }

type Module struct {
	Funcs []*Func
}

type Param struct {
	Name string
	Type Type
	Slot int
}

type Func struct {
	Name   string
	Params []Param
	Ret    Type
	Body   *Block
	Slots  int // number of local slots (params included)
	Pos    token.Pos
}

type Stmt interface {
	stmtNode()
}

type Block struct {
	Stmts []Stmt
}

func (*Block) stmtNode() {}

type LetStmt struct {
	Slot int
	Name string
	Type Type
	Init Expr
}

func (*LetStmt) stmtNode() {}

type AssignStmt struct {
	Slot  int
	Name  string
	Type  Type
	Value Expr
}

func (*AssignStmt) stmtNode() {}

type IfStmt struct {
	Cond Expr
	Then *Block
	Else *Block
}

func (*IfStmt) stmtNode() {}

type WhileStmt struct {
	Cond Expr
	Body *Block
}

func (*WhileStmt) stmtNode() {}

type ReturnStmt struct {
	Value Expr // nil for void return
}

func (*ReturnStmt) stmtNode() {}

type ExprStmt struct {
	X Expr
}

func (*ExprStmt) stmtNode() {}

type Expr interface {
	exprNode()
	TypeOf() Type
}

type IntLit struct {
	Value int64
	Typ   Type
}

func (*IntLit) exprNode()      {}
func (e *IntLit) TypeOf() Type { return e.Typ }

type BoolLit struct {
	Value bool
}

func (*BoolLit) exprNode()    {}
func (*BoolLit) TypeOf() Type { return Bool }

type Ident struct {
	Slot int
	Name string
	Typ  Type
}

func (*Ident) exprNode()      {}
func (e *Ident) TypeOf() Type { return e.Typ }

type Unary struct {
	Op  token.Type
	X   Expr
	Typ Type
}

func (*Unary) exprNode()      {}
func (e *Unary) TypeOf() Type { return e.Typ }

type Binary struct {
	Op  token.Type
	L   Expr
	R   Expr
	Typ Type
}

func (*Binary) exprNode()      {}
func (e *Binary) TypeOf() Type { return e.Typ }

type Call struct {
	Name string
	Args []Expr
	Typ  Type
}

func (*Call) exprNode()      {}
func (e *Call) TypeOf() Type { return e.Typ }
