// Package lexer turns TSN source text into tokens.
package lexer

import (
	"fmt"

	"github.com/TSNLang/TSN/internal/diag"
	"github.com/TSNLang/TSN/internal/token"
)

type lexer struct {
	src    string
	pos    int
	line   int
	col    int
	tokens []token.Token
	diags  []diag.Diagnostic
}

// Tokenize lexes src and returns all tokens (always ending with EOF) plus diagnostics.
func Tokenize(src string) ([]token.Token, []diag.Diagnostic) {
	l := &lexer{src: src, line: 1, col: 1}
	l.run()
	return l.tokens, l.diags
}

func (l *lexer) curPos() token.Pos {
	return token.Pos{Line: l.line, Col: l.col}
}

func (l *lexer) atEnd() bool {
	return l.pos >= len(l.src)
}

func (l *lexer) peek() byte {
	if l.atEnd() {
		return 0
	}
	return l.src[l.pos]
}

func (l *lexer) peekNext() byte {
	if l.pos+1 >= len(l.src) {
		return 0
	}
	return l.src[l.pos+1]
}

func (l *lexer) advance() byte {
	ch := l.src[l.pos]
	l.pos++
	if ch == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return ch
}

func (l *lexer) errorf(pos token.Pos, format string, args ...any) {
	l.diags = append(l.diags, diag.Diagnostic{Pos: pos, Msg: fmt.Sprintf(format, args...)})
}

func (l *lexer) skipSpaceAndComments() {
	for !l.atEnd() {
		ch := l.peek()
		switch ch {
		case ' ', '\t', '\r', '\n':
			l.advance()
			continue
		case '/':
			if l.peekNext() == '/' {
				for !l.atEnd() && l.peek() != '\n' {
					l.advance()
				}
				continue
			}
			if l.peekNext() == '*' {
				start := l.curPos()
				l.advance() // /
				l.advance() // *
				closed := false
				for !l.atEnd() {
					if l.peek() == '*' && l.peekNext() == '/' {
						l.advance()
						l.advance()
						closed = true
						break
					}
					l.advance()
				}
				if !closed {
					l.errorf(start, "unterminated block comment")
				}
				continue
			}
		}
		break
	}
}

func isIdentStart(ch byte) bool {
	return ch == '_' || (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
}

func isIdentPart(ch byte) bool {
	return isIdentStart(ch) || (ch >= '0' && ch <= '9')
}

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

func (l *lexer) run() {
	for {
		l.skipSpaceAndComments()
		if l.atEnd() {
			l.tokens = append(l.tokens, token.Token{Type: token.EOF, Pos: l.curPos()})
			return
		}

		pos := l.curPos()
		ch := l.peek()

		if isIdentStart(ch) {
			start := l.pos
			for !l.atEnd() && isIdentPart(l.peek()) {
				l.advance()
			}
			lit := l.src[start:l.pos]
			l.tokens = append(l.tokens, token.Token{Type: token.LookupIdent(lit), Literal: lit, Pos: pos})
			continue
		}

		if isDigit(ch) {
			start := l.pos
			for !l.atEnd() && isDigit(l.peek()) {
				l.advance()
			}
			lit := l.src[start:l.pos]
			l.tokens = append(l.tokens, token.Token{Type: token.Int, Literal: lit, Pos: pos})
			continue
		}

		emit := func(t token.Type) {
			l.tokens = append(l.tokens, token.Token{Type: t, Literal: string(ch), Pos: pos})
		}
		two := func(next byte, single, pair token.Type) {
			l.advance()
			if l.peek() == next {
				l.advance()
				l.tokens = append(l.tokens, token.Token{Type: pair, Literal: string([]byte{ch, next}), Pos: pos})
			} else {
				l.tokens = append(l.tokens, token.Token{Type: single, Literal: string(ch), Pos: pos})
			}
		}

		switch ch {
		case '+':
			l.advance()
			emit(token.Plus)
		case '-':
			l.advance()
			emit(token.Minus)
		case '*':
			l.advance()
			emit(token.Star)
		case '/':
			l.advance()
			emit(token.Slash)
		case '%':
			l.advance()
			emit(token.Percent)
		case '(':
			l.advance()
			emit(token.LParen)
		case ')':
			l.advance()
			emit(token.RParen)
		case '{':
			l.advance()
			emit(token.LBrace)
		case '}':
			l.advance()
			emit(token.RBrace)
		case ';':
			l.advance()
			emit(token.Semicolon)
		case ',':
			l.advance()
			emit(token.Comma)
		case ':':
			l.advance()
			emit(token.Colon)
		case '=':
			two('=', token.Assign, token.Eq)
		case '!':
			two('=', token.Bang, token.Neq)
		case '<':
			two('=', token.Lt, token.Lte)
		case '>':
			two('=', token.Gt, token.Gte)
		case '&':
			if l.peekNext() == '&' {
				l.advance()
				l.advance()
				l.tokens = append(l.tokens, token.Token{Type: token.And, Literal: "&&", Pos: pos})
			} else {
				l.advance()
				l.errorf(pos, "unexpected character %q (did you mean '&&'?)", ch)
			}
		case '|':
			if l.peekNext() == '|' {
				l.advance()
				l.advance()
				l.tokens = append(l.tokens, token.Token{Type: token.Or, Literal: "||", Pos: pos})
			} else {
				l.advance()
				l.errorf(pos, "unexpected character %q (did you mean '||'?)", ch)
			}
		default:
			l.advance()
			l.errorf(pos, "unexpected character %q", ch)
		}
	}
}
