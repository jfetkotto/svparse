package sema

import "testing"

// Library and method additions of IEEE 1800-2023 (7.12.4, 7.12.5, 8.30), and
// packed arrays of aggregates behind a typedef (7.4.1).
func TestAdditions2023(t *testing.T) {
	m, c := model(t, `class c;
endclass
class a;
  class b;
    typedef int t;
  endclass
endclass
class p #(type T = int);
  typedef T::x::y u;
endclass
module m;
  typedef struct packed { logic [3:0] f; } [2:0] s_t;
  typedef union soft { logic [1:0] x; logic y; } [1:0] v_t;
  s_t s;
  v_t v;
  localparam int X = $bits(s) * 100 + $bits(v);
  weak_reference #(c) w;
  a::b::t n;
  int q[3];
  bit flags[3];
  initial begin
    flags = q.map(e) with (e == 1);
    q = q.map() with (item + 1'b1);
    q = q.map(e, at) with (e + e.at);
    q = q.find(e, at) with (e.at > 0);
    s[1].f = 0;
  end
endmodule`)
	sym, _ := defScope(t, m, c, "m").Own("X")
	if v, ds := m.ParamValue(sym, nil); len(ds) != 0 || v.String() != "32'sh000004b4" { // 1204
		t.Errorf("X = %v %v", v, ds)
	}
	if ds := append(m.Diagnostics(), m.CheckNames()...); len(ds) != 0 {
		t.Errorf("diagnostics: %v", ds)
	}
}
