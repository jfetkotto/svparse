package sema

import (
	"math/rand"
	"testing"
	"time"

	"github.com/jfetkotto/svparse/v2/ast"
)

// propagateRef is propagate as it was before the descent stopped at a node that
// already has the context's shape: it visits the whole subtree every time.
func propagateRef(n BoundExpr, t Type) {
	if IsInvalid(t) || !IsIntegral(t) {
		return
	}
	setType := func(info *exprInfo) bool {
		if IsInvalid(info.typ) || !IsIntegral(info.typ) {
			return false
		}
		info.typ = intT(widthOf(t), IsSigned(t), IsFourState(info.typ) || IsFourState(t))
		return true
	}
	switch n := n.(type) {
	case *BLiteral:
		if n.Kind == ast.LitUnbasedUnsized {
			setType(&n.exprInfo)
		}
	case *BUnary:
		if n.Op == "+" || n.Op == "-" || n.Op == "~" {
			if setType(&n.exprInfo) {
				propagateRef(n.X, n.typ)
			}
		}
	case *BBinary:
		switch {
		case arithOps[n.Op]:
			if setType(&n.exprInfo) {
				n.OperandType = n.typ
				propagateRef(n.X, n.typ)
				propagateRef(n.Y, n.typ)
			}
		case shiftOps[n.Op]:
			if setType(&n.exprInfo) {
				n.OperandType = n.typ
				propagateRef(n.X, n.typ)
			}
		}
	case *BCond:
		if setType(&n.exprInfo) {
			propagateRef(n.Then, n.typ)
			propagateRef(n.Else, n.typ)
		}
	}
}

// randTree builds a context-determined operator tree the way the binder does:
// operands are bound first, then the node takes its type and gives it to them
// with prop (bindBinary, bindCond and the unary case of bindSelf).
func randTree(rng *rand.Rand, depth int, prop func(BoundExpr, Type)) BoundExpr {
	leafType := func() Type {
		return intT(1+rng.Intn(12), rng.Intn(2) == 0, rng.Intn(2) == 0)
	}
	if depth == 0 || rng.Intn(5) == 0 {
		if rng.Intn(4) == 0 {
			return &BLiteral{exprInfo: exprInfo{leafType(), nil}, Kind: ast.LitUnbasedUnsized}
		}
		return &BLiteral{exprInfo: exprInfo{leafType(), nil}, Kind: ast.LitInt}
	}
	switch rng.Intn(4) {
	case 0:
		x := randTree(rng, depth-1, prop)
		n := &BUnary{exprInfo: exprInfo{x.Type(), nil}, Op: []string{"-", "~", "+", "!"}[rng.Intn(4)], X: x}
		return n
	case 1:
		t, f := randTree(rng, depth-1, prop), randTree(rng, depth-1, prop)
		u := unify(t.Type(), f.Type())
		prop(t, u)
		prop(f, u)
		return &BCond{exprInfo{u, nil}, &BLiteral{exprInfo: exprInfo{intT(1, false, false), nil}}, t, f}
	case 2:
		x, y := randTree(rng, depth-1, prop), randTree(rng, depth-1, prop)
		n := &BBinary{exprInfo: exprInfo{Invalid, nil}, Op: []string{"<<", ">>", ">>>"}[rng.Intn(3)], X: x, Y: y, OperandType: Invalid}
		n.typ, n.OperandType = x.Type(), x.Type()
		return n
	}
	x, y := randTree(rng, depth-1, prop), randTree(rng, depth-1, prop)
	n := &BBinary{exprInfo: exprInfo{Invalid, nil}, Op: []string{"+", "-", "*", "&", "|", "^"}[rng.Intn(6)], X: x, Y: y, OperandType: Invalid}
	u := unify(x.Type(), y.Type())
	n.typ, n.OperandType = u, u
	prop(x, u)
	prop(y, u)
	return n
}

// shape lists the type and operand type of every node, in order.
func shape(e BoundExpr) []Type {
	var out []Type
	WalkBound(e, func(n BoundExpr) bool {
		out = append(out, n.Type())
		if b, ok := n.(*BBinary); ok {
			out = append(out, b.OperandType)
		}
		return true
	})
	return out
}

// TestPropagateMatchesFullWalk binds random operator trees twice, once with the
// current propagate and once with the reference, then applies a random outer
// context to both, and requires every node to end with the same width,
// signedness and four-state-ness.
func TestPropagateMatchesFullWalk(t *testing.T) {
	for seed := int64(0); seed < 3000; seed++ {
		fast := randTree(rand.New(rand.NewSource(seed)), 5, propagate)
		slow := randTree(rand.New(rand.NewSource(seed)), 5, propagateRef)
		ctx := intT(1+int(seed%20), seed%3 == 0, seed%2 == 0)
		propagate(fast, ctx)
		propagateRef(slow, ctx)
		a, b := shape(fast), shape(slow)
		if len(a) != len(b) {
			t.Fatalf("seed %d: %d nodes against %d", seed, len(a), len(b))
		}
		for i := range a {
			if widthOf(a[i]) != widthOf(b[i]) || IsSigned(a[i]) != IsSigned(b[i]) || IsFourState(a[i]) != IsFourState(b[i]) {
				t.Fatalf("seed %d: node %d is %v, the full walk gives %v", seed, i, a[i], b[i])
			}
		}
	}
}

// TestPropagateScale guards against walking the whole subtree at every level of
// an operator chain: a chain of n terms must cost about n, not n squared.
func TestPropagateScale(t *testing.T) {
	run := func(n int) time.Duration {
		var e BoundExpr = &BLiteral{exprInfo: exprInfo{intT(8, false, false), nil}}
		start := time.Now()
		for i := 0; i < n; i++ {
			y := &BLiteral{exprInfo: exprInfo{intT(8, false, false), nil}}
			u := unify(e.Type(), y.Type())
			node := &BBinary{exprInfo: exprInfo{u, nil}, Op: "+", X: e, Y: y, OperandType: u}
			propagate(e, u)
			propagate(y, u)
			e = node
		}
		return time.Since(start)
	}
	run(1000)
	small, big := run(10000), run(40000)
	if big > 12*small+50*time.Millisecond {
		t.Errorf("a chain of 40000 terms took %v against %v for 10000: not linear", big, small)
	}
}
