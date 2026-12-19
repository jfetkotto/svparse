package ident

import "testing"

func TestCanon(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"cpu3", "cpu3"},
		{`\cpu3`, "cpu3"}, // LRM 5.6.1
		{`\_a`, "_a"},
		{`\int`, "int"}, // a user-defined identifier, spelled like the keyword
		{`\a+b`, "a+b"},
		{`\g[0]`, "g[0]"},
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
