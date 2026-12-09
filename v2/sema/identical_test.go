package sema

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/svint"
)

func idConst(t *testing.T, lit string) Const {
	t.Helper()
	v, err := svint.ParseLiteral(lit)
	if err != nil {
		t.Fatal(err)
	}
	return Const{Kind: ConstInt, Int: v}
}

func nested(c Const, levels int) Const {
	for i := 0; i < levels; i++ {
		c = Const{Kind: ConstArray, Elems: []Const{c}}
	}
	return c
}

// TestConstIdentical checks that Identical is exact: it is what lets two
// instances be given one body, so it must never say two different values are
// the same, whatever Hash would.
func TestConstIdentical(t *testing.T) {
	same := [][2]string{{"8'd3", "8'd3"}, {"4'bx01z", "4'bx01z"}, {"8'sd3", "8'sd3"}}
	for _, p := range same {
		if !idConst(t, p[0]).Identical(idConst(t, p[1])) {
			t.Errorf("%s and %s are the same value", p[0], p[1])
		}
	}
	differ := [][2]string{
		{"8'd3", "8'd4"}, {"8'd3", "9'd3"}, {"8'd3", "8'sd3"}, {"4'b0000", "4'b000x"}, {"4'bx", "4'bz"},
		{"4'b0", "4'bx"}, {"8'd3", "32'd3"},
	}
	for _, p := range differ {
		if idConst(t, p[0]).Identical(idConst(t, p[1])) {
			t.Errorf("%s and %s are different values", p[0], p[1])
		}
	}
	if (Const{Kind: ConstReal, Real: 1}).Identical(Const{Kind: ConstInt, Int: svint.FromUint64(32, 1)}) {
		t.Error("a real and an integer are different values")
	}
	if (Const{Kind: ConstString, Str: "a"}).Identical(Const{Kind: ConstString, Str: "b"}) {
		t.Error("two different strings are different values")
	}
	// Past the depth Hash looks to, values that differ only in their innermost
	// element hash alike; they must still not be called identical.
	for _, levels := range []int{3, maxDepth - 1, maxDepth, maxDepth + 1, maxDepth + 20} {
		a, b := nested(idConst(t, "8'd1"), levels), nested(idConst(t, "8'd2"), levels)
		if a.Identical(b) {
			t.Errorf("values nested %d deep differing in the innermost element are called identical", levels)
		}
		if levels > maxDepth && a.Hash() != b.Hash() {
			t.Errorf("expected a hash collision at %d levels, which is what makes the exact check necessary", levels)
		}
	}
	if !nested(idConst(t, "8'd1"), 3).Identical(nested(idConst(t, "8'd1"), 3)) {
		t.Error("equal shallow aggregates should be identical")
	}
}
