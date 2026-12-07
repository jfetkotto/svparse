package preprocessor

import (
	"strings"
	"testing"
)

// A block comment in a macro's text, on one line or several, does not stop
// later line comments ending in a backslash from continuing it (LRM 22.5.1).
func TestDefineWithBlockCommentAndLineComments(t *testing.T) {
	for _, comment := range []string{"/* c */\\", "/*\\\nc\\\n*/\\", "/*\\\nc\\\n*/ // why \\"} {
		src := "`define P\\\n" + comment + "\nlocalparam x = { 1'b0 // zero \\\n  , 1'b1 // one \\\n  };\n`P\n"
		res := PreprocessDetailed("t.sv", src, nil, Options{})
		if len(res.Errors) != 0 {
			t.Fatalf("%q: errors: %+v", comment, res.Errors)
		}
		var got []string
		for _, tok := range res.Tokens {
			got = append(got, tok.Text)
		}
		want := "localparam x = { 1'b0 , 1'b1 } ;"
		if s := strings.TrimSpace(strings.Join(got, " ")); s != want {
			t.Errorf("%q: expanded to %q, want %q", comment, s, want)
		}
	}
}
