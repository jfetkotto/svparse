package sema

import "testing"

// Specializations of a parameterized class are distinct types (LRM 8.25), a
// typed mailbox carries one type (15.4), and a type declared in a design
// element is one type per instance (6.22.1).
func TestClassSpecializationRules(t *testing.T) {
	const box = "class Box #(type T = int, int N = 1); T v; endclass "
	cases := []struct {
		name, src, want string
	}{
		{"same values", "module m; " + box + "Box #(int, 1) a; Box #(int, 1) b; initial a = b; endmodule", ""},
		{"default equals explicit", "module m; " + box + "Box #() a; Box #(int, 1) b; initial a = b; endmodule", ""},
		{"member type ok", "module m; " + box + "Box #(string) b; initial b.v = \"x\"; endmodule", ""},
		{"bare scope", "module m; class C #(int N = 2); static function int f(); return N; endfunction endclass int x; initial x = C::f(); endmodule", "invalid-expression"},
		{"defaulted scope", "module m; class C #(int N = 2); static function int f(); return N; endfunction endclass int x; initial x = C #()::f(); endmodule", ""},
		{"mailbox put ok", "module m; mailbox #(int) mb = new; initial mb.put(3); endmodule", ""},
		{"untyped mailbox", "module m; mailbox mb = new; initial mb.put(\"s\"); endmodule", ""},
		{"instance own type", "module sub; typedef struct {int A;} t; t v; endmodule module top; sub s1(); initial s1.v = s1.v; endmodule", ""},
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

func TestSameClassSpecialization(t *testing.T) {
	g := &Class{Name: "Box"}
	a := &Class{Name: "Box", Generic: g, key: "N=1"}
	b := &Class{Name: "Box", Generic: g, key: "N=2"}
	a2 := &Class{Name: "Box", Generic: g, key: "N=1"}
	other := &Class{Name: "Other"}
	for _, c := range []struct {
		x, y *Class
		want bool
	}{{a, a2, true}, {a, b, false}, {a, g, true}, {g, b, true}, {a, other, false}} {
		if got := sameClass(c.x, c.y); got != c.want {
			t.Errorf("sameClass(%v, %v) = %v, want %v", c.x, c.y, got, c.want)
		}
		if got := c.x.DerivesFrom(c.y); got != c.want {
			t.Errorf("DerivesFrom(%v, %v) = %v, want %v", c.x, c.y, got, c.want)
		}
	}
}
