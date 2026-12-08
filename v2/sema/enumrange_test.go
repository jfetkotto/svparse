package sema

import "testing"

// "name[N]" and "name[N:M]" declare numbered constants (LRM 6.19.2).
func TestEnumMemberRanges(t *testing.T) {
	m, c := model(t, `module m;
  typedef enum {S[3] = 4, T[2:3], U, V[8'd2:1] = 20, W} e_t;
  e_t e = S2;
  localparam int P = S0*1000000 + S2*10000 + T2*1000 + T3*100 + U;
  localparam int Q = V2*100 + V1*10 + W;
endmodule`)
	top := defScope(t, m, c, "m")
	// 4067809 and 2232
	for name, want := range map[string]string{"P": "32'sh003e11e1", "Q": "32'sh000008b8"} {
		sym, _ := top.Own(name)
		v, ds := m.ParamValue(sym, nil)
		if len(ds) != 0 || v.String() != want {
			t.Errorf("%s = %v %v, want %s", name, v, ds, want)
		}
	}
	if ds := append(m.Diagnostics(), m.CheckNames()...); len(ds) != 0 {
		t.Errorf("diagnostics: %v", ds)
	}
}
