// Package token defines the lexical tokens of the TSN language.
package token

import "fmt"

// Type is the kind of a lexical token.
type Type int

const (
	Illegal Type = iota
	EOF
	Ident
	Int

	// Keywords
	Function
	Let
	If
	Else
	While
	Return
	True
	False

	// Operators and punctuation
	Plus
	Minus
	Star
	Slash
	Percent
	Eq
	Neq
	Lt
	Lte
	Gt
	Gte
	And
	Or
	Bang
	Assign
	Semicolon
	Comma
	Colon
	LParen
	RParen
	LBrace
	RBrace
)

var keywords = map[string]Type{
	"function": Function,
	"let":      Let,
	"if":       If,
	"else":     Else,
	"while":    While,
	"return":   Return,
	"true":     True,
	"false":    False,
}

// LookupIdent returns the keyword type for s, or Ident if s is not a keyword.
func LookupIdent(s string) Type {
	if t, ok := keywords[s]; ok {
		return t
	}
	return Ident
}

var names = map[Type]string{
	Illegal:   "illegal",
	EOF:       "EOF",
	Ident:     "identifier",
	Int:       "integer",
	Function:  "'function'",
	Let:       "'let'",
	If:        "'if'",
	Else:      "'else'",
	While:     "'while'",
	Return:    "'return'",
	True:      "'true'",
	False:     "'false'",
	Plus:      "'+'",
	Minus:     "'-'",
	Star:      "'*'",
	Slash:     "'/'",
	Percent:   "'%'",
	Eq:        "'=='",
	Neq:       "'!='",
	Lt:        "'<'",
	Lte:       "'<='",
	Gt:        "'>'",
	Gte:       "'>='",
	And:       "'&&'",
	Or:        "'||'",
	Bang:      "'!'",
	Assign:    "'='",
	Semicolon: "';'",
	Comma:     "','",
	Colon:     "':'",
	LParen:    "'('",
	RParen:    "')'",
	LBrace:    "'{'",
	RBrace:    "'}'",
}

func (t Type) String() string {
	if s, ok := names[t]; ok {
		return s
	}
	return fmt.Sprintf("token(%d)", int(t))
}

// Pos is a 1-based source position.
type Pos struct {
	Line int
	Col  int
}

// Token is a single lexical token.
type Token struct {
	Type    Type
	Literal string
	Pos     Pos
}
