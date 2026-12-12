package sema

import "testing"

// Primitive rules of LRM chapter 29.
func TestUDPRules(t *testing.T) {
	cases := []struct {
		name, src, want string
	}{
		{"conflicting rows", "primitive p (output y, input a); table 0 : 1; 0 : 0; endtable endprimitive", "invalid-type"},
		{"output not first", "primitive p (input a, output y); table 0 : 1; endtable endprimitive", "invalid-type"},
		{"row too short", "primitive p (output y, input a, b); table 0 : 1; endtable endprimitive", "invalid-type"},
		{"vector port", "primitive p (output y, input [3:0] a); table 0 : 1; endtable endprimitive", "invalid-type"},
		{"inout", "primitive p (output y, inout a); table 0 : 1; endtable endprimitive", "invalid-type,invalid-type"},
		{"bad initial", "primitive p (output reg q, input d); initial q = 2; table 0 : ? : 0; endtable endprimitive", "invalid-type"},
		{"initial on a combinational one", "primitive p (output q, input d); initial q = 1'b0; table 0 : 1; endtable endprimitive", "invalid-type"},
		{"sequential row too short", "primitive p (output reg q, input d); table 0 : 0; endtable endprimitive", "invalid-type"},
		{"good combinational", "primitive p (output y, input a, b); table 0 0 : 0; 1 1 : 1; endtable endprimitive", ""},
		{"good sequential", "primitive p (output reg q, input d); initial q = 1'b0; table 0 : ? : 0; 1 : ? : 1; endtable endprimitive", ""},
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
