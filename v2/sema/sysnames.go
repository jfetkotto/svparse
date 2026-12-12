package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// systemNameRules checks a system call: the bit-counting functions take a bit vector, and the
// seed of a $dist_ function or $random is a variable (LRM 20.15, 20.9).
func (b *binder) systemNameRules(e ast.Expr, name string, src []ast.Expr, args []BoundExpr) {
	switch name {
	case "$countones", "$onehot", "$onehot0", "$isunknown", "$countbits":
		if len(args) > 0 {
			if _, isReal := Resolve(args[0].Type()).(*Real); isReal {
				b.errorf(diag.CodeIncompatibleTypes, src[0].Pos(), "%s takes a bit vector, not %s (LRM 20.9)", name, args[0].Type())
			}
		}
	case "$dist_uniform", "$dist_normal", "$dist_exponential", "$dist_poisson", "$dist_chi_square", "$dist_t", "$dist_erlang":
		if len(src) > 0 && !isLvalueExpr(src[0]) {
			b.errorf(diag.CodeInvalidExpression, src[0].Pos(), "the seed of %s is a variable (LRM 20.15)", name)
		}
	}
}
