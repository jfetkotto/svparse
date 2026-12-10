package lint

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/sema"
)

func init() {
	Register(Rule{
		Name:     "sign-compare",
		Doc:      "a comparison of a signed and an unsigned vector: both are compared as unsigned, so a negative value compares as a large one (LRM 11.8.1)",
		Severity: diag.Warning,
		Check:    checkSignCompare,
	})
}

// comparisonOps are the relational and equality operators (LRM 11.4.4, 11.4.5,
// 11.4.6), whose operands are converted to a common type before comparing.
var comparisonOps = map[string]bool{
	"<": true, "<=": true, ">": true, ">=": true, "==": true, "!=": true,
	"===": true, "!==": true, "==?": true, "!=?": true,
}

// checkSignCompare reports a comparison whose operands are vectors of different
// signedness (LRM 11.8.1: the expression is then unsigned, so "i < n" with a
// negative signed i is false). As slang does, an operand whose value would be
// the same read either way does not count: a literal whose top bit is 0 ("5"),
// '0 and '1, a comparison, and arithmetic of such operands. A genvar is never
// negative where it is compared. Only built-in integral types and their
// one-dimensional vectors are compared; enums, structs and arrays are not.
func checkSignCompare(c *Context) {
	eachOperands(c, comparisonOps, func(w *operandWalker, _ string, at ast.Position, x, y sema.BoundExpr, xt, yt sema.Type) bool {
		if !simpleVector(xt) || !simpleVector(yt) || sema.IsSigned(xt) == sema.IsSigned(yt) {
			return false
		}
		if genvarName(x) || genvarName(y) {
			return false
		}
		if xs, ys := effectiveSign(x), effectiveSign(y); xs == signEither || ys == signEither || xs == ys {
			return false
		}
		w.c.Report(at, "comparison of %s with %s, which differ in signedness: both are compared as unsigned", xt, yt)
		return true
	})
}

// simpleVector reports whether t is a built-in integral type or a
// one-dimensional vector of bits.
func simpleVector(t sema.Type) bool {
	_, ok := sema.Resolve(t).(*sema.Integral)
	return ok
}

func genvarName(be sema.BoundExpr) bool {
	n, ok := be.(*sema.BName)
	return ok && n.Sym != nil && n.Sym.Kind == sema.SymGenvar
}

type sign uint8

const (
	signUnsigned sign = iota
	signSigned
	signEither // the value is the same read as signed or as unsigned
)

func signOf(t sema.Type) sign {
	if sema.IsSigned(t) {
		return signSigned
	}
	return signUnsigned
}

// both is the sign of an operator over two operands: either if one is, else
// signed only if both are (LRM 11.8.1).
func both(a, b sign) sign {
	switch {
	case a == signEither:
		return b
	case b == signEither:
		return a
	case a == signSigned && b == signSigned:
		return signSigned
	}
	return signUnsigned
}

// effectiveSign is the signedness an operand really needs, as slang works it
// out: a literal that stays positive read as signed could be either, as could
// '0 and '1; a negation is signed; arithmetic takes both operands' sign, a
// shift its left one; a comparison or logical operator yields 0 or 1.
func effectiveSign(be sema.BoundExpr) sign {
	switch e := be.(type) {
	case *sema.BLiteral:
		switch e.Kind {
		case ast.LitUnbasedUnsized, ast.LitString:
			return signEither
		case ast.LitInt:
			v := e.Value
			if w := v.Width(); w > 0 && v.IsKnown() && v.Bit(w-1) == 0 {
				return signEither
			}
			if !v.IsKnown() {
				return signEither
			}
		}
	case *sema.BUnary:
		switch e.Op {
		case "+", "~":
			return effectiveSign(e.X)
		case "-":
			return signSigned
		}
	case *sema.BBinary:
		switch e.Op {
		case "+", "-", "*", "/", "%", "&", "|", "^", "~^", "^~":
			return both(effectiveSign(e.X), effectiveSign(e.Y))
		case "<<", ">>", "<<<", ">>>", "**":
			return effectiveSign(e.X)
		case "==", "!=", "===", "!==", "<", "<=", ">", ">=", "==?", "!=?", "&&", "||", "->", "<->":
			return signEither
		}
	case *sema.BCond:
		return both(effectiveSign(e.Then), effectiveSign(e.Else))
	}
	return signOf(be.Type())
}
