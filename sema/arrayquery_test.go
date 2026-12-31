package sema

import "testing"

func TestDimensionsOfDynamicAggregateMember(t *testing.T) {
	fixed := &Struct{Members: []Member{{Name: "n", Type: typeInt}}}
	nested := &Struct{Members: []Member{{Name: "inner", Type: &UnpackedArray{Elem: fixed, Range: Range{1, 0}}}}}
	outer := &UnpackedArray{Elem: nested, Range: Range{6, 0}}
	check := func(wantDynamic bool) {
		t.Helper()
		dims, unpacked, complete, dynamic := dimensionsOf(outer)
		if len(dims) != 1 || unpacked != 1 || !complete || dynamic != wantDynamic {
			t.Fatalf("dimensionsOf: got %v, %d, %t, %t; want one complete unpacked dimension, dynamic=%t", dims, unpacked, complete, dynamic, wantDynamic)
		}
	}

	check(false)
	// Model a malformed type graph to ensure that a cycle does not hide a
	// dynamic member later in the same aggregate.
	fixed.Members = append(fixed.Members, Member{Name: "cycle", Type: outer})
	check(false)
	fixed.Members = append(fixed.Members, Member{Name: "items", Type: &Queue{Elem: typeInt}})
	check(true)
}

func TestArrayQueryDeepAggregate(t *testing.T) {
	var elem Type = &Queue{Elem: typeInt}
	for i := 0; i < 64; i++ {
		elem = &UnpackedArray{Elem: elem, Range: Range{0, 0}}
	}
	root := &Struct{Members: []Member{{Name: "items", Type: elem}}}
	if _, _, _, dynamic := dimensionsOf(root); !dynamic {
		t.Fatal("lost the queue under 64 fixed dimensions")
	}
}
