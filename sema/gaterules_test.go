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
