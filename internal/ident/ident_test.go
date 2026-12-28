package ident

import "testing"

func TestCanon(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"cpu3", "cpu3"},
		{`\cpu3`, "cpu3"}, // LRM 5.6.1
		{`\_a`, "_a"},
		{`\int`, "int"}, // a user-defined identifier, spelled like the keyword
		{`\a+b`, `\a+b`},
		{`\g[0]`, `\g[0]`},   // one identifier, never element g[0]
		{`\$unit`, `\$unit`}, // a system name is never escaped (LRM 5.6.3)
		{`\1abc`, `\1abc`},
		{`\\x`, `\\x`},
		{`\`, `\`},
		{"", ""},
	} {
		if got := Canon(c.in); got != c.want {
			t.Errorf("Canon(%q) = %q, want %q", c.in, got, c.want)
		}
		if got := Canon(Canon(c.in)); got != Canon(c.in) {
			t.Errorf("Canon is not idempotent on %q: %q", c.in, got)
		}
	}
}

func TestSame(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"a", "a", true},
		{`\a`, "a", true},
		{"a", `\a`, true},
		{`\a`, `\a`, true},
		{"a", "b", false},
		{`\a`, "A", false},
		{`\a+b`, "a", false},
		{`\$unit`, "$unit", false},
	} {
		if got := Same(c.a, c.b); got != c.want {
			t.Errorf("Same(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestBare(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"a", "a"}, {`\a`, "a"}, {`\a+b`, "a+b"}, {`\$x`, "$x"}, {`\`, `\`},
	} {
		if got := Bare(c.in); got != c.want {
			t.Errorf("Bare(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// Canon is on every name lookup: it must not allocate.
func TestCanonDoesNotAllocate(t *testing.T) {
	names := []string{"plain_name", `\escaped`, `\a+b`}
	if n := testing.AllocsPerRun(100, func() {
		for _, s := range names {
			_ = Canon(s)
			_ = Same(s, "plain_name")
		}
	}); n != 0 {
		t.Errorf("Canon allocates %v times a run", n)
	}
}

func TestElem(t *testing.T) {
	for _, c := range []struct{ name, sel, want string }{
		{"g", "[0]", "g[0]"},
		{`\g`, "[0]", `\g [0]`},
		{`\g [0]`, "[1]", `\g [0][1]`},
		{`\g[0]`, "[1]", `\g[0] [1]`},
	} {
		if got := Elem(c.name, c.sel); got != c.want {
			t.Errorf("Elem(%q, %q) = %q, want %q", c.name, c.sel, got, c.want)
		}
	}
}

func TestSamePath(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"g[0]", `\g [0]`, true},
		{`\g [0][1]`, "g[0][1]", true},
		{"u", `\u`, true},
		{"g[0]", `\g[0]`, false}, // LRM 5.6.1: one identifier, not an element
		{`\g[0]`, `\g [0]`, false},
		{`\g[0]`, `\g[0]`, true},
		{`\g[0] [1]`, `\g[0] [1]`, true},
		{`\g[0] [1]`, "g[0][1]", false},
		{"g[0]", "g[1]", false},
		{"g[0]", "g", false},
		{`\a+b`, "a+b", false},
	} {
		if got := SamePath(c.a, c.b); got != c.want {
			t.Errorf("SamePath(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestElemOf(t *testing.T) {
	for _, c := range []struct {
		a, name string
		want    bool
	}{
		{"g[0]", "g", true},
		{"g[0]", `\g`, true},
		{`\g [0]`, "g", true},
		{`\g[0]`, "g", false}, // LRM 5.6.1: one identifier, not an element
		{"g", "g", false},
		{"h[0]", "g", false},
	} {
		if got := ElemOf(c.a, c.name); got != c.want {
			t.Errorf("ElemOf(%q, %q) = %v, want %v", c.a, c.name, got, c.want)
		}
	}
}

func TestName(t *testing.T) {
	for a, want := range map[string]string{"u": "u", "u[1]": "u", "u[1][0]": "u", `\u [1]`: `\u`, `\u[1]`: `\u[1]`, "": ""} {
		if got := Name(a); got != want {
			t.Errorf("Name(%q) = %q, want %q", a, got, want)
		}
	}
}
