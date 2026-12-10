package lint

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/sema"
	"github.com/jfetkotto/svparse/v2/svint"
)

func init() {
	Register(Rule{
		Name:     "arith-op-mismatch",
		Doc:      "an arithmetic operator on operands of different types, so the narrower one is silently extended (LRM 11.6.1)",
		Severity: diag.Hint,
		Check: func(c *Context) {
			eachOperands(c, arithOps, opMismatch("arithmetic"))
		},
	})
	Register(Rule{
		Name:     "bitwise-op-mismatch",
		Doc:      "a bitwise operator on operands of different types, so the narrower one is silently extended (LRM 11.6.1)",
		Severity: diag.Hint,
		Check: func(c *Context) {
			eachOperands(c, bitwiseOps, opMismatch("bitwise"))
		},
	})
}

var (
	arithOps   = map[string]bool{"+": true, "-": true, "*": true, "/": true, "%": true}
	bitwiseOps = map[string]bool{"&": true, "|": true, "^": true, "^~": true, "~^": true}
)

// opMismatch reports an operator whose operands have different types: both
// are extended to the wider before the operation (LRM 11.6.1, 11.8.2), which
// is usually meant but sometimes hides a lost carry or a wrong width. It
// follows slang's arith-op-mismatch and bitwise-op-mismatch:
//
//   - Vectors of the same width, or where each side's value fits in the
//     other's type, are fine; a constant side fits any width. "count + 1"
//     and "a & 8'hF0" with a 4-bit a are not reported.
//   - Operands of different signedness count, as in slang, unless one of
//     them can be read either way; where both vary, sign-mixing reports
//     them instead, as a warning.
//   - Any other numeric types that do not match, such as an enum and a
//     vector or a packed struct and a vector, are reported, unless one is
//     real and the other an integer constant.
func opMismatch(kind string) operandCheck {
	return func(w *operandWalker, op string, at ast.Position, x, y sema.BoundExpr, xt, yt sema.Type) bool {
		// A genvar is a constant of the loop, whatever its type (slang).
		if genvarName(x) || genvarName(y) || signMixed(x, y, xt, yt) || !w.mismatch(x, y, xt, yt, true) {
			return false
		}
		w.c.Report(at, "%s operator %s on operands of different types, %s and %s", kind, op, xt, yt)
		return true
	}
}

// mismatch reports whether x and y, of their own types xt and yt, are of
// different types in a way slang's analyzeOpTypes warns of. signs says whether
// a difference of signedness alone counts; where it does not, another rule
// reports it.
func (w *operandWalker) mismatch(x, y sema.BoundExpr, xt, yt sema.Type, signs bool) bool {
	if sema.IsInvalid(xt) || sema.IsInvalid(yt) || sema.Matches(xt, yt) {
		return false
	}
	switch {
	case simpleVector(xt) && simpleVector(yt):
		if sema.IsSigned(xt) != sema.IsSigned(yt) {
			if xs, ys := effectiveSign(x), effectiveSign(y); xs != signEither && ys != signEither && xs != ys {
				return signs
			}
		}
		return !w.fits(x, y, xt, yt)
	case sema.IsNumeric(xt) && sema.IsNumeric(yt):
		return !(sema.IsReal(xt) && sema.IsIntegral(yt) && w.isConstant(y) ||
			sema.IsReal(yt) && sema.IsIntegral(xt) && w.isConstant(x))
	}
	return false
}

// fits reports whether each operand's value fits in the other's type, xt and
// yt being their own types: their
// widths are equal, or the bits each really needs are no more than the
// other's width, a constant counting as wide enough for anything.
func (w *operandWalker) fits(x, y sema.BoundExpr, xt, yt sema.Type) bool {
	xw, ok1 := sema.Bits(xt)
	yw, ok2 := sema.Bits(yt)
	if !ok1 || !ok2 || xw == yw {
		return true
	}
	xe, ok1 := w.effectiveWidth(x)
	ye, ok2 := w.effectiveWidth(y)
	if !ok1 || !ok2 {
		return true
	}
	if xe <= yw && xw >= ye {
		return true
	}
	if w.isConstant(x) {
		xw = svint.MaxWidth
	}
	if w.isConstant(y) {
		yw = svint.MaxWidth
	}
	return xe <= yw && xw >= ye
}

func (w *operandWalker) isConstant(be sema.BoundExpr) bool {
	_, ok := w.constant(be)
	return ok
}

// oneBitCalls are the system functions whose result is only ever 0 or 1.
var oneBitCalls = map[string]bool{
	"$test$plusargs": true, "$value$plusargs": true, "$cast": true,
	"randomize": true, "rand_mode": true, "exists": true,
}

// effectiveWidth is the number of bits an operand's value really needs, as
// slang works it out: a constant (a literal, parameter or enum member) needs
// the bits of its value; '0 and '1 one; arithmetic the wider operand's; a
// shift its left operand's; a comparison or logical operator one.
func (w *operandWalker) effectiveWidth(be sema.BoundExpr) (int, bool) {
	switch e := be.(type) {
	case *sema.BLiteral:
		switch e.Kind {
		case ast.LitUnbasedUnsized:
			return 1, true
		case ast.LitInt:
			return valueWidth(e.Value), true
		}
	case *sema.BName:
		if e.Sym != nil && (e.Sym.Kind == sema.SymParameter || e.Sym.Kind == sema.SymEnumMember) {
			if c, ok := w.constant(e); ok && c.Kind == sema.ConstInt {
				return valueWidth(c.Int), true
			}
			return 0, false
		}
	case *sema.BUnary:
		switch e.Op {
		case "+", "-", "~":
			return w.effectiveWidth(e.X)
		}
	case *sema.BBinary:
		switch e.Op {
		case "+", "-", "*", "/", "%", "&", "|", "^", "^~", "~^":
			a, ok1 := w.effectiveWidth(e.X)
			b, ok2 := w.effectiveWidth(e.Y)
			return max(a, b), ok1 && ok2
		case "<<", ">>", "<<<", ">>>", "**":
			return w.effectiveWidth(e.X)
		case "==", "!=", "===", "!==", "<", "<=", ">", ">=", "==?", "!=?", "&&", "||", "->", "<->":
			return 1, true
		}
	case *sema.BCond:
		if c, ok := w.constant(e.Cond); ok && c.Kind == sema.ConstInt && c.Int.IsKnown() {
			if c.Int.OnesCount() > 0 {
				return w.effectiveWidth(e.Then)
			}
			return w.effectiveWidth(e.Else)
		}
		a, ok1 := w.effectiveWidth(e.Then)
		b, ok2 := w.effectiveWidth(e.Else)
		return max(a, b), ok1 && ok2
	case *sema.BCall:
		if oneBitCalls[e.Name] || oneBitCalls[e.Method] {
			return 1, true
		}
	}
	return sema.Bits(be.Type())
}

// valueWidth is the bits a constant needs: all of them if any is unknown, the
// fewest that hold it as a signed number if it is negative, and otherwise up
// to its highest 1.
func valueWidth(v svint.Value) int {
	n := v.Width()
	if !v.IsKnown() {
		return n
	}
	if v.Signed() && n > 0 && v.Bit(n-1) == svint.Bit1 {
		i := n - 1
		for i > 0 && v.Bit(i-1) == svint.Bit1 {
			i--
		}
		return i + 1 // the last of the leading ones is the sign bit
	}
	for i := n - 1; i >= 0; i-- {
		if v.Bit(i) == svint.Bit1 {
			return i + 1
		}
	}
	return 0
}
