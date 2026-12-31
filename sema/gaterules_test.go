package sema

import "testing"

// Gate rules of LRM 28.
func TestGateRules(t *testing.T) {
	cases := []struct {
		name, body, want string
	}{
		{"three delays on and", "and #(1, 2, 3) (y, a, b);", "invalid-type"},
		{"three delays on bufif", "bufif1 #(1, 2, 3) (y, a, b);", ""},
		{"buf with one terminal", "buf (y);", "invalid-type"},
		{"cmos with two terminals", "cmos (y, a);", "invalid-type"},
		{"duplicate gate names", "and g (y, a, b); or g (y, a, b);", "invalid-type"},
		{"both strengths for 0", "and (strong0, weak0) (y, a, b);", "invalid-type"},
		{"both highz", "and (highz0, highz1) (y, a, b);", "invalid-type"},
		{"good strengths", "and (strong0, weak1) (y, a, b);", ""},
		{"pullup strength0", "pullup (strong0) (y);", "invalid-type"},
		{"pullup strength1", "pullup (strong1) (y);", ""},
		{"pullup with an input", "pullup (y, a);", "invalid-type"},
		{"tran with three", "tran (a, b, y);", "invalid-type"},
		{"array width", "wire [3:0] v; wire [5:0] w; and g [3:0] (v, w, w);", "invalid-type,invalid-type"},
		{"array of the right width", "wire [3:0] v, w; and g [3:0] (v, w, w);", ""},
	}
	for _, c := range cases {
		src := "module m; wire a, b, y; " + c.body + " endmodule"
		got := codes(checkSrc(t, src))
		if ds := checkNames(t, src); len(ds) > 0 {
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

// LRM A.2.2.2 and A.3.2 distinguish highz drive substitutions from
// pull strengths and disallow charge keywords in either kind of pair.
func TestStrengthValues(t *testing.T) {
	const prefix = `primitive inv(output y, input a); table 0:1; 1:0; endtable endprimitive
module m; wire a,b,y; `
	for _, tc := range []struct{ item, clause string }{
		{"assign (weak0,strong0) b=1;", "A.2.2.2"},
		{"assign (highz1,highz0) b=1;", "A.2.2.2"},
		{"assign (medium,weak1) b=1;", "A.2.2.2"},
		{"inv (weak1,highz1) u(y,a);", "A.2.2.2"},
		{"inv (weak0,small) u(y,a);", "A.2.2.2"},
		{"and (large,weak1) (y,a,b);", "A.2.2.2"},
		{"pullup (highz1) (a);", "A.3.2"},
		{"pulldown (highz0) (a);", "A.3.2"},
		{"pulldown (strong1) (a);", "28.10"},
		{"pullup (weak0,highz1) (a);", "A.3.2"},
		{"pulldown (pull1,supply1) (a);", "A.3.2"},
		{"pullup (small,strong1) (a);", "A.3.2"},
	} {
		if ds := checkNames(t, prefix+tc.item+" endmodule"); len(ds) != 1 || ds[0].Clause != tc.clause {
			t.Errorf("%s: expected 1 %s error, got %+v", tc.item, tc.clause, ds)
		}
	}
	if ds := checkNames(t, prefix+`
  assign (highz1,supply0) y=a;
  inv (strong1,highz0) u(y,a);
  buf (weak0,highz1) (y,b);
  wire (highz0,pull1) n=a;
  pulldown (pull0) (b);
  pullup (supply1,weak0) (a);
  pulldown (strong0,pull1) (y);
endmodule`); len(ds) != 0 {
		t.Errorf("unexpected strength diagnostics: %+v", ds)
	}
}
