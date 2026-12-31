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
	var elem Type = &Struct{Members: []Member{{Name: "items", Type: &Queue{Elem: typeInt}}}}
	for i := 0; i < 64; i++ {
		elem = &UnpackedArray{Elem: elem, Range: Range{0, 0}}
	}
	if _, _, _, dynamic := dimensionsOf(elem); !dynamic {
		t.Fatal("lost the queue under 64 fixed dimensions")
	}
}

// The length of a string member can change without changing the bounds of
// its enclosing unpacked array (LRM 6.16, 7.4.2, 20.7).
func TestArrayQueryStringMember(t *testing.T) {
	m, c := model(t, `module top;
  typedef struct { string name; } rec;
  typedef rec arr[2];
  arr vals;
  string names[2][3];
endmodule`)
	s := defScope(t, m, c, "top")
	for expr, want := range map[string]int64{
		"$size(vals)": 2, "$size(arr)": 2,
		"$size(names, 1)": 2, "$size(names, 2)": 3,
	} {
		if v, ok := mustEval(t, m, s, expr).Int64(); !ok || v != want {
			t.Errorf("%s = %d, known=%t, want %d", expr, v, ok, want)
		}
	}
}
