package sema

import (
	"fmt"
	"strings"
	"testing"
)

// A pattern item given to many elements ("default:", a replication) is bound
// and evaluated once and the result shared between the elements (LRM 10.9.1).
// What each element holds must not change with that, and an element written
// later must not write the others through the shared value.
func TestPatternFillSharedItems(t *testing.T) {
	m, c := model(t, `module top;
  typedef struct { int a; byte b [2]; } s_t;
  localparam int D [4] = '{default: 3};
  localparam int R [4] = '{2{7, 8}};
  localparam int K [3] = '{1: 5, default: 9};
  localparam s_t S [2] = '{default: 4};
  localparam int T [3] = '{int: 6};
  function automatic int write_one();
    int a [2][2] = '{default: '{default: 1}};
    a[0][1] = 5;
    return a[1][1] * 10 + a[0][1];
  endfunction
  localparam int W = write_one();
  logic [7:0] v = D[0] + R[1] + K[0] + S[1].a + T[2] + W;
endmodule`)
	top := defScope(t, m, c, "top")
	for _, tc := range []struct{ name, want string }{
		{"D", "'{32'sh00000003, 32'sh00000003, 32'sh00000003, 32'sh00000003}"},
		{"R", "'{32'sh00000007, 32'sh00000008, 32'sh00000007, 32'sh00000008}"},
		{"K", "'{32'sh00000009, 32'sh00000005, 32'sh00000009}"},
		{"S", "'{'{32'sh00000004, '{8'sh04, 8'sh04}}, '{32'sh00000004, '{8'sh04, 8'sh04}}}"},
		{"T", "'{32'sh00000006, 32'sh00000006, 32'sh00000006}"},
		{"W", "32'sh0000000f"},
	} {
		sym, ok := top.Own(tc.name)
		if !ok {
			t.Fatalf("no parameter %s", tc.name)
		}
		v, ds := m.ParamValue(sym, nil)
		if len(ds) != 0 {
			t.Errorf("%s: %v", tc.name, ds)
			continue
		}
		if got := fmt.Sprint(v); got != tc.want {
			t.Errorf("%s = %s, want %s", tc.name, got, tc.want)
		}
	}
}

// A bound pattern holds what is written in it, not one item per element of
// its target (LRM 10.9.1, and an array may have 2^24 elements, LRM 7.4.2): a
// default, a replication and the stretches between index keys are each one
// item with a run, and Len and Elements still give every element in order.
func TestPatternRunsAreCompact(t *testing.T) {
	m, c := model(t, `module top;
  typedef struct { int a; byte b; int c; } s_t;
  logic [7:0] big [16777216];
  int six [6];
  s_t s;
  typedef struct packed { logic [3:0] x; } p_t;
  typedef struct { p_t a; p_t b; int c; } n_t;
  typedef int T;
  typedef struct { T a; T b; byte c; } t_t;
  n_t ns;
  t_t ts;
  initial begin big[0] = 0; six[0] = 0; s.a = 0; ns.c = 0; ts.c = 0; end
endmodule`)
	top := defScope(t, m, c, "top")
	typeOf := func(name string) Type {
		sym, ok := top.Own(name)
		if !ok {
			t.Fatalf("no %s", name)
		}
		ty, _ := m.TypeOf(sym)
		return ty
	}
	bind := func(target, expr string) *BAssignPattern {
		t.Helper()
		be, ds := m.BindAssign(top, typeOf(target), parseExprText(t, expr))
		if len(ds) != 0 {
			t.Fatalf("%s: %v", expr, ds)
		}
		p, ok := be.(*BAssignPattern)
		if !ok {
			t.Fatalf("%s bound to %T", expr, be)
		}
		return p
	}
	for _, tc := range []struct {
		target, expr string
		items        int
		runs         string
		values       string // every element, for a small target
	}{
		{"big", "'{default: 0}", 1, "[{1 16777216}]", ""},
		{"big", "'{8388608{8'h1, 8'h2}}", 2, "[{2 8388608}]", ""},
		{"big", "'{0: 1, 100: 2, default: 3}", 4, "[{1 1} {1 99} {1 1} {1 16777115}]", ""},
		{"six", "'{1: 5, 3: 7, default: 9}", 5, "[{4 1} {1 2}]", "9 5 9 7 9 9"},
		{"six", "'{3{1, 2}}", 2, "[{2 3}]", "1 2 1 2 1 2"},
		{"six", "'{1, 2, 3, 4, 5, 6}", 6, "[]", "1 2 3 4 5 6"},
		{"six", "'{int: 4}", 1, "[{1 6}]", "4 4 4 4 4 4"},
		{"s", "'{default: 1}", 3, "[]", "1 1 1"},
		{"s", "'{a: 1, b: 2, c: 3}", 3, "[]", "1 2 3"},
		// Members of one type object are still one item each.
		{"ns", "'{default: 1}", 3, "[]", ""},
		{"ts", "'{default: 1}", 3, "[]", "1 1 1"},
		{"ts", "'{T: 4, default: 1}", 3, "[]", "4 4 1"},
	} {
		p := bind(tc.target, tc.expr)
		if len(p.Items) != tc.items || len(p.ElemTypes) != tc.items || fmt.Sprint(p.Runs) != tc.runs {
			t.Errorf("%s: %d items, runs %v; want %d items, runs %s", tc.expr, len(p.Items), p.Runs, tc.items, tc.runs)
		}
		size := 6
		switch tc.target {
		case "big":
			size = 16777216
		case "s", "ns", "ts":
			size = 3
		}
		if p.Len() != size {
			t.Errorf("%s: Len %d, want %d", tc.expr, p.Len(), size)
		}
		if tc.values == "" {
			continue
		}
		var got []string
		for it, et := range p.Elements() {
			if et == nil {
				t.Errorf("%s: an element has no type", tc.expr)
			}
			c, _ := m.EvalBound(it, nil)
			v, _ := c.Int.Int64()
			got = append(got, fmt.Sprint(v))
		}
		if strings.Join(got, " ") != tc.values {
			t.Errorf("%s: elements %v, want %s", tc.expr, got, tc.values)
		}
	}
	// A struct's members that share a value share the bound value.
	if p := bind("ns", "'{default: 1}"); p.Items[0] != p.Items[1] || p.Runs != nil {
		t.Error("members a and b of one type should share one bound value, without runs")
	}
	// The value between index keys is bound once, however many stretches it
	// fills.
	p := bind("big", "'{0: 1, 100: 2, default: 3}")
	if p.Items[1] != p.Items[3] {
		t.Error("the default between index keys was bound twice")
	}
}
