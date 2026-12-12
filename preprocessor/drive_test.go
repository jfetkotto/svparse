package preprocessor

import (
	"slices"
	"testing"
)

// The directive marks each design element declared while it is in force, and
// carries to the next file of a unit with the macros (LRM 3.12.1, 22.9).
func TestUnconnectedDriveCarries(t *testing.T) {
	first := PreprocessDetailed("a.sv", "`unconnected_drive pull1\n", nil, Options{})
	second := PreprocessDetailed("b.sv", "module m; endmodule\n", nil, Options{Macros: first.Macros})
	if len(second.Tokens) == 0 || second.Tokens[0].Drive != DrivePull1 {
		t.Errorf("%v", second.Tokens)
	}
	if got := first.Macros.Update(first.Macros, []string{"X"}); got.drive != DrivePull1 {
		t.Error("Update lost the drive")
	}
	if got := first.Macros.WithoutFile("a.sv"); got.drive != DrivePull1 {
		t.Error("WithoutFile lost the drive")
	}
}

// `nounconnected_drive and `resetall end it; a bad argument leaves it as it
// was.
func TestUnconnectedDriveEnds(t *testing.T) {
	src := "module a; endmodule\n`unconnected_drive pull0\nmodule b; endmodule\n" +
		"`unconnected_drive bogus\nmodule c; endmodule\n`nounconnected_drive\nmodule d; endmodule\n" +
		"`unconnected_drive pull1\nmodule e; endmodule\n`resetall\nmodule f; endmodule\n"
	var got []Drive
	for _, tok := range PreprocessDetailed("a.sv", src, nil, Options{}).Tokens {
		if tok.Text == "module" {
			got = append(got, tok.Drive)
		}
	}
	want := []Drive{DriveNone, DrivePull0, DrivePull0, DriveNone, DrivePull1, DriveNone}
	if !slices.Equal(got, want) {
		t.Errorf("drives %v, want %v", got, want)
	}
}

// A caller that carries the definitions from file to file sees a change of the
// setting as it sees a change of definition.
func TestUnconnectedDriveChangeIsVisible(t *testing.T) {
	run := func(src string, start *Macros) Result {
		return PreprocessDetailed("a.sv", src, nil, Options{Macros: start, RecordReferences: true})
	}
	const name = "`unconnected_drive"
	pulled := run("`define A\n`unconnected_drive pull1\n`define b\n", nil)
	plain := run("`define A\n`define b\n", nil)
	if !slices.Contains(pulled.Written, name) || slices.Contains(plain.Written, name) {
		t.Errorf("written: %q, %q", pulled.Written, plain.Written)
	}
	if got := pulled.Macros.Changed(plain.Macros); !slices.Equal(got, []string{name}) {
		t.Errorf("Changed: %q", got)
	}
	if got := pulled.Macros.Changed(nil); !slices.Equal(got, []string{"A", name, "b"}) {
		t.Errorf("Changed(nil): %q", got)
	}
	if got := plain.Macros.Differ(pulled.Macros, []string{"A", name}); !slices.Equal(got, []string{name}) {
		t.Errorf("Differ: %q", got)
	}

	// A module reads the setting it starts with, unless the file sets its own.
	user := run("module m; endmodule\n", plain.Macros)
	own := run("`unconnected_drive pull0\nmodule m; endmodule\n", plain.Macros)
	if !slices.Contains(user.References, name) || slices.Contains(own.References, name) {
		t.Errorf("references: %q, %q", user.References, own.References)
	}

	// What a file does to one starting set can be applied to another.
	for _, src := range []string{"`unconnected_drive pull0\n", "`nounconnected_drive\n", "`resetall\n", "`define C\n"} {
		for _, start := range []*Macros{nil, plain.Macros, pulled.Macros} {
			for _, other := range []*Macros{nil, plain.Macros, pulled.Macros} {
				before, want := run(src, start), run(src, other)
				got := other.Update(before.Macros, before.Written)
				if left := got.Changed(want.Macros); len(left) != 0 {
					t.Errorf("%q: Update differs from preprocessing in %q", src, left)
				}
			}
		}
	}
}
