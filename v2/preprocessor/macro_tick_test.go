package preprocessor

import (
	"strings"
	"testing"
)

// Substitution is textual (LRM 22.5.1), so a tick written against a formal
// argument is one token with what the actual begins with.
func TestTickBeforeFormalArgument(t *testing.T) {
	for _, c := range []struct{ arg, want string }{
		{"{1, 2}", "'{ 1 , 2 }"},
		{"1", "'1"},
		{"hF", "'hF"},
	} {
		// Written against the argument, or across the LRM's `` delimiter.
		for _, body := range []string{"'v", "'``v"} {
			toks, errs := pp(t, "`define P(v) "+body+"\n`P("+c.arg+")\n")
			if len(errs) != 0 {
				t.Errorf("%s %s: %v", body, c.arg, errs)
			}
			if got := strings.TrimSpace(strings.Join(texts(toks), " ")); got != c.want {
				t.Errorf("%s %s: got %q, want %q", body, c.arg, got, c.want)
			}
		}
	}
}

func TestTickThatNoArgumentCompletes(t *testing.T) {
	for name, src := range map[string]string{
		"not a formal": "`define P(v) 'q\n`P(1)\n",
		"bad actual":   "`define P(v) 'v\n`P(q)\n",
	} {
		_, errs := pp(t, src)
		if len(errs) != 1 || !strings.Contains(errs[0].Message, "malformed numeric literal") {
			t.Errorf("%s: %v", name, errs)
		}
	}
	for name, src := range map[string]string{
		"skipped define": "`ifdef NOPE\n`define P(v) 'v\n`endif\n",
		"never used":     "`define P(v) 'v\n",
		"cast":           "`define P(v) int'(v)\n`P(1)\n",
		"fill literal":   "`define P(x) 'x\n`P(5)\n",
		"in a string":    "`define P(M) `\"'M'`\"\n`P(go)\n",
	} {
		if _, errs := pp(t, src); len(errs) != 0 {
			t.Errorf("%s: %v", name, errs)
		}
	}
}
