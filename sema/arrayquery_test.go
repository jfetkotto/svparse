package sema

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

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

// A constant query inspects its entire first argument without reading the
// selected value or running the index expression (LRM 20.7, 6.23).
func TestArrayQueryDynamicElement(t *testing.T) {
	m, c := model(t, `module top;
  class C;
    bit [3:0] field;
    static bit [3:0] shared;
  endclass
  C obj;
  int data[4], offsets[];
  logic [5:0] rows[], q[$], by_key[int], fixed_rows[2], grid[2][];
  typedef struct { logic [5:0] data; } record_t;
  record_t records[];
  int i;
  string text;
endmodule`)
	s := defScope(t, m, c, "top")
	for _, expr := range []string{
		"$size(rows[0])", "$left(rows[i][4:2])", "$right(by_key[1])",
		"$high(q[0])", "$low(records[0].data)", "$increment(grid[0][0])",
		"$dimensions(rows[0] + 6'd1)", "$unpacked_dimensions(fixed_rows[rows[0]])",
		"$size(text[i])", "$size(obj.field)", "$size(data.sum() with (item + offsets[0]))",
	} {
		if _, ds := evalStr(t, m, s, expr, nil); len(ds) != 1 || ds[0].Code != diag.CodeNotConstant || ds[0].Clause != "20.7" {
			t.Errorf("%s: want one nonconstant query diagnostic under 20.7, got %v", expr, ds)
		}
	}
	for expr, want := range map[string]int64{
		"$size(fixed_rows[i])": 6, "$dimensions(fixed_rows[i])": 1,
		"$bits(rows[0])": 6, "$size(obj.shared)": 4, "$size(data.sum() with (item + i))": 32,
	} {
		if v, ok := mustEval(t, m, s, expr).Int64(); !ok || v != want {
			t.Errorf("%s = %d, known=%t, want %d", expr, v, ok, want)
		}
	}
}

// An instance property has the same owner with and without "this" (LRM
// 8.11, 8.19). A static property belongs to the class itself (LRM 8.9).
func TestArrayQueryImplicitProperty(t *testing.T) {
	m, c := model(t, `module top;
  class C;
    logic [12:0] prop;
    static logic [12:0] shared;
    function int f(); return 0; endfunction
  endclass
endmodule`)
	s := defScope(t, m, c, "top").Lookup("C").Symbol.Child.Lookup("f").Symbol.Child
	for _, expr := range []string{"$size(prop)", "$size(this.prop)"} {
		if _, ds := evalStr(t, m, s, expr, nil); len(ds) != 1 || ds[0].Code != diag.CodeNotConstant || ds[0].Clause != "20.7" {
			t.Errorf("%s: want one nonconstant query diagnostic under 20.7, got %v", expr, ds)
		}
	}
	for _, expr := range []string{"$size(shared)", "$size(this.shared)"} {
		if v, ok := mustEval(t, m, s, expr).Int64(); !ok || v != 13 {
			t.Errorf("%s = %d, known=%t, want 13", expr, v, ok)
		}
	}
}

func TestNestedDynamicDimension(t *testing.T) {
	m, c := model(t, `module top;
  int data[3][][5], q[2][$], assoc[4][int], fixed_rows[2][3];
  int i;
  localparam int D = 1;
endmodule`)
	s := defScope(t, m, c, "top")
	for _, fn := range []string{"$size", "$left", "$right", "$low", "$high", "$increment"} {
		for _, a := range []string{"data", "q", "assoc"} {
			expr := fn + "(" + a + ", D+1)"
			_, ds := m.Bind(s, parseExprText(t, expr))
			if len(ds) != 1 || ds[0].Code != diag.CodeInvalidExpression || ds[0].Clause != "20.7.1" {
				t.Errorf("%s: want one 20.7.1 error, got %v", expr, ds)
			}
		}
	}
	for _, expr := range []string{"$size(data,1)", "$size(data,3)", "$size(data[2],1)", "$size(data,i)", "$size(fixed_rows,2)", "$dimensions(data)", "$unpacked_dimensions(data)"} {
		if _, ds := m.Bind(s, parseExprText(t, expr)); len(ds) != 0 {
			t.Errorf("%s: %v", expr, ds)
		}
	}
}
