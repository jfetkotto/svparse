package sema

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/svint"
)

// An inner loop's value hides an outer one of the same genvar, and the chain a
// block shares with its parent is not changed by the block's own values.
func TestGenvarsChain(t *testing.T) {
	i, j := &Symbol{Name: "i"}, &Symbol{Name: "j"}
	val := func(n int64) Const { return intConst(svint.FromInt64(32, n)) }
	var none *Genvars
	if _, ok := none.Lookup(i); ok || none.Len() != 0 {
		t.Fatal("an empty chain gives nothing")
	}
	outer := none.With(i, val(1)).With(j, val(2))
	inner := outer.With(i, val(3))
	if c, _ := inner.Lookup(i); c.Int.String() != val(3).Int.String() {
		t.Errorf("inner i = %v, want 3", c.Int)
	}
	if c, _ := outer.Lookup(i); c.Int.String() != val(1).Int.String() {
		t.Errorf("outer i = %v, want 1: the parent's chain changed", c.Int)
	}
	if inner.Len() != 2 {
		t.Errorf("inner gives %d symbols, want 2 (i once)", inner.Len())
	}
	seen := map[*Symbol]int{}
	for s, c := range inner.All() {
		seen[s]++
		if s == i && c.Int.String() != val(3).Int.String() {
			t.Errorf("All gives i = %v, want the innermost 3", c.Int)
		}
	}
	if seen[i] != 1 || seen[j] != 1 {
		t.Errorf("All yields %v, want each symbol once", seen)
	}
}
