// Package diag defines compiler diagnostics with source positions.
package diag

import (
	"fmt"

	"github.com/TSNLang/TSN/internal/token"
)

// Diagnostic is a single compiler error with a source position.
type Diagnostic struct {
	Pos token.Pos
	Msg string
}

func (d Diagnostic) Error() string {
	if d.Pos.Line > 0 {
		return fmt.Sprintf("%d:%d: error: %s", d.Pos.Line, d.Pos.Col, d.Msg)
	}
	return "error: " + d.Msg
}
