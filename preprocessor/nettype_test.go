package preprocessor

import (
	"slices"
	"testing"
)

// The directive carries to the next file of a unit with the macros (LRM
// 3.12.1).
func TestDefaultNettypeCarries(t *testing.T) {
	first := PreprocessDetailed("a.sv", "`default_nettype none\n", nil, Options{})
	second := PreprocessDetailed("b.sv", "module m; endmodule\n", nil, Options{Macros: first.Macros})
	if len(second.Tokens) == 0 || second.Tokens[0].Nettype.String() != "none" {
		t.Errorf("%v", second.Tokens)
	}
	if got := first.Macros.Update(first.Macros, []string{"X"}); got.nettype != first.Macros.nettype {
		t.Error("Update lost the nettype")
	}
}

// A caller that carries the definitions from file to file sees a change of the
// setting as it sees a change of definition.
func TestDefaultNettypeChangeIsVisible(t *testing.T) {
	run := func(src string, start *Macros) Result {
		return PreprocessDetailed("a.sv", src, nil, Options{Macros: start, RecordReferences: true})
	}
	const name = "`default_nettype"
	none := run("`define A\n`default_nettype none\n`define b\n", nil)
	plain := run("`define A\n`define b\n", nil)
	if !slices.Contains(none.Written, name) || slices.Contains(plain.Written, name) {
		t.Errorf("written: %q, %q", none.Written, plain.Written)
	}
	if got := none.Macros.Changed(plain.Macros); !slices.Equal(got, []string{name}) {
		t.Errorf("Changed: %q", got)
	}
	// In name order among the definitions, as Changed promises.
	if got := none.Macros.Changed(nil); !slices.Equal(got, []string{"A", name, "b"}) {
		t.Errorf("Changed(nil): %q", got)
	}
	if got := plain.Macros.Differ(none.Macros, []string{"A", name}); !slices.Equal(got, []string{name}) {
		t.Errorf("Differ: %q", got)
	}

	// A module reads the setting it starts with, unless the file sets its own.
	user := run("module m; endmodule\n", plain.Macros)
	own := run("`default_nettype wire\nmodule m; endmodule\n", plain.Macros)
	if !slices.Contains(user.References, name) || slices.Contains(own.References, name) {
		t.Errorf("references: %q, %q", user.References, own.References)
	}

	// What a file does to one starting set can be applied to another.
	for _, src := range []string{"`default_nettype none\n", "`resetall\n", "`define C\n"} {
		for _, start := range []*Macros{nil, plain.Macros, none.Macros} {
			for _, other := range []*Macros{nil, plain.Macros, none.Macros} {
				before, want := run(src, start), run(src, other)
				got := other.Update(before.Macros, before.Written)
				if left := got.Changed(want.Macros); len(left) != 0 {
					t.Errorf("%q: Update differs from preprocessing in %q", src, left)
				}
			}
		}
	}
}
