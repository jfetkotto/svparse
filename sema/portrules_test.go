package sema

import "testing"

// Port declaration rules of LRM 23.2.2 and 23.5.
func TestPortDeclarationRules(t *testing.T) {
	cases := []struct {
		name, src, want string
	}{
		{"non-ANSI port never declared", "module m (a, b); input a; endmodule", "invalid-type"},
		{"non-ANSI ports declared", "module m (a, b); input a; output b; endmodule", ""},
		{"ANSI continuation", "module m (input logic a, b); endmodule", ""},
		{"inout variable", "module m (inout var logic a); endmodule", "invalid-type"},
		{"inout default", "module m (inout wire a = 1'b0); endmodule", "invalid-type"},
		{"output net default", "module m (output wire a = 1'b0); endmodule", "invalid-type"},
		{"output variable default", "module m (output logic a = 1'b0); endmodule", ""},
		{"input default", "module m (input a = 1'b0); endmodule", ""},
		{"non-ANSI default", "module m (a); input a = 1; endmodule", "invalid-type"},
		{"extern port count", "extern module m (input a, output b); module m (input a); endmodule", "invalid-type"},
		{"extern matches", "extern module m (input a, output b); module m (input a, output b); endmodule", ""},
	}
	for _, c := range cases {
		got := codes(checkSrc(t, c.src))
		if ds := checkNames(t, c.src); len(ds) > 0 {
			if got != "" {
				got += ","
			}
			got += codes(ds)
		}
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
