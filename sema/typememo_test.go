package sema

import "testing"

// deepChain is a chain of unpacked structs n deep, each holding the one
// below it, over leaf.
func deepChain(n int, leaf Type, packed bool) []*Struct {
	out := []*Struct{{Packed: packed, Members: []Member{{Name: "x", Type: leaf}}}}
	for i := 1; i < n; i++ {
		out = append(out, &Struct{Packed: packed, Members: []Member{{Name: "a", Type: out[i-1]}}})
	}
	return out
}

// A walk that keeps what it found for each struct does not keep what it found
// below its depth bound as the struct's own: met higher up, a struct seen
// there first is looked into again. top holds the 70-deep chain first, below
// which the walk is cut short, and then chain[40] itself, which the deep walk
// met (and kept, being past the first memoAfter results) 30 levels down.
func TestTypeMemoKeepsNoDepthCutResult(t *testing.T) {
	logic := &Integral{Base: BaseLogic, HasRange: true, Range: Range{7, 0}}
	chain := deepChain(70, logic, false)
	top := &Struct{Members: []Member{{Name: "deep", Type: chain[69]}, {Name: "near", Type: chain[40]}}}
	if !holdsFourState(top, 0) {
		t.Error("holdsFourState: the four-state member of near was not found")
	}
	if n, ok := objectBits(top); !ok || n != 9 {
		t.Errorf("objectBits: want 9 (8 bits near, the deep one cut short to 1), got %d %v", n, ok)
	}

	tp := &TypeParam{}
	pchain := deepChain(70, tp, true)
	ptop := &Struct{Packed: true, Members: []Member{{Name: "deep", Type: pchain[69]}, {Name: "near", Type: pchain[40]}}}
	if !packedHoldsTypeParam(ptop, 0) {
		t.Error("packedHoldsTypeParam: the type parameter in near was not found")
	}
}
