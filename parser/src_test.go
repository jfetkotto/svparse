package parser

import (
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
)

// src prints e without spaces, "" for nil, so a test can name an expression
// as compactly as it wrote it.
func src(e ast.Expr) string {
	if e == nil {
		return ""
	}
	return strings.ReplaceAll(ast.ExprString(e), " ", "")
}
