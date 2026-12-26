package sema

import "testing"

// Looked at as it is declared, a class has no values: what it names of another
// by its own parameters has none either, nor one from the defaults, and nothing
// is said of that. What does not rest on them is known. (Y is 7 in every B, which
// only the text of W tells.)
func TestMembersOfAClassAsDeclared(t *testing.T) {
	m, c := model(t, `class A #(int n = 1); localparam int V = n + 100; localparam int W = 7; typedef logic [n-1:0] T; T v; endclass
class B #(int n = 1);
  localparam int U = A#(n)::V;
  localparam int X = A#(5)::V;
  localparam int Y = A#(n)::W;
  static A#(n) h;
  static A#(5) k;
  localparam int S = $bits(h.v);
  localparam int Q = $bits(k.v);
endclass
class D extends A#(9); localparam int L = V; endclass
module m; endmodule`)
	module := defScope(t, m, c, "m")
	for _, c := range []struct {
		class, name string
		want        int64 // -1 if it is not known
	}{{"B", "U", -1}, {"B", "X", 105}, {"B", "Y", -1}, {"B", "S", -1}, {"B", "Q", 5}, {"D", "L", 109}} {
		for range 2 { // the second answer comes from the cache
			sym, _ := module.Lookup(c.class).Symbol.Child.Own(c.name)
			v, ds := m.ParamValue(sym, nil)
			got := int64(-1)
			if i, ok := v.Int64(); ok {
				got = i
			}
			if got != c.want || len(ds) != 0 {
				t.Errorf("%s::%s = %d %v, want %d", c.class, c.name, got, ds, c.want)
			}
		}
	}
}
