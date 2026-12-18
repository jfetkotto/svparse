package sema

import (
	"fmt"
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
