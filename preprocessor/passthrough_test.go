package preprocessor

import (
	"reflect"
	"testing"
)

// passThroughCases are files with no backtick token, which take the pass
// through path, and files with one, which do not.
var passThroughCases = []string{
	"module m; wire a; endmodule\ninterface i; endinterface\nprogram p; endprogram",
	"macromodule m(input a); assign b = a; endmodule // `define in a comment",
	"module m; string s = \"`x\"; endmodule",
	"/* `ifdef X */ module m; endmodule",
	"",
	"module m; logic \xff; endmodule \"unterminated",
	"`define W 8\nmodule m; logic [`W-1:0] a; endmodule",
	"module m; `ifdef X wire a; `endif endmodule",
}

// A file with no directive comes out of passThrough as run would have made
// it: the same tokens, errors, references and macros, whatever the files
// before it left in force.
func TestPassThroughMatchesRun(t *testing.T) {
	prior := PreprocessDetailed("prior.sv", "`default_nettype none\n`unconnected_drive pull1\n`define X 1\n", nil, Options{})
	for _, src := range passThroughCases {
		for _, opts := range []Options{{}, {Macros: prior.Macros, RecordReferences: true, KeepComments: true}} {
			comparePassThrough(t, src, opts)
		}
	}
}

func FuzzPassThroughMatchesRun(f *testing.F) {
	for _, src := range passThroughCases {
		f.Add(src)
	}
	prior := PreprocessDetailed("prior.sv", "`default_nettype none\n`unconnected_drive pull1\n", nil, Options{})
	f.Fuzz(func(t *testing.T, src string) {
		comparePassThrough(t, src, Options{})
		comparePassThrough(t, src, Options{Macros: prior.Macros, RecordReferences: true})
	})
}

func comparePassThrough(t *testing.T, src string, opts Options) {
	t.Helper()
	got := newPreprocessor(nil).preprocess("t.sv", src, opts)
	copying := newPreprocessor(nil)
	copying.copyAlways = true
	want := copying.preprocess("t.sv", src, opts)
	if len(got.Tokens) != len(want.Tokens) {
		t.Fatalf("%q: %d tokens, want %d", src, len(got.Tokens), len(want.Tokens))
	}
	for i := range got.Tokens {
		if !sameToken(got.Tokens[i], want.Tokens[i]) {
			t.Fatalf("%q: token %d is %+v, want %+v", src, i, got.Tokens[i], want.Tokens[i])
		}
	}
	got.Tokens, want.Tokens = nil, nil
	if got.Macros.root == want.Macros.root && got.Macros.nettype == want.Macros.nettype && got.Macros.drive == want.Macros.drive {
		got.Macros, want.Macros = nil, nil
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%q: result %+v, want %+v", src, got, want)
	}
}

// sameToken compares two tokens and the chains of invocations they came from.
func sameToken(a, b Token) bool {
	for range maxMacroChain {
		x, y := a, b
		x.InvokedFrom, y.InvokedFrom = nil, nil
		if x != y || (a.InvokedFrom == nil) != (b.InvokedFrom == nil) {
			return false
		}
		if a.InvokedFrom == nil {
			return true
		}
		a, b = *a.InvokedFrom, *b.InvokedFrom
	}
	return true
}
