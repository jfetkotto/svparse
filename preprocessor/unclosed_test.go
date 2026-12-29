package preprocessor

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jfetkotto/svparse/v2/token"
)

// A list never closed is what a file holds while it is being typed: it is
// reported, and what follows it is still read (LRM 22.5.1).

const unclosedAfter = "\nmodule m2;\n  logic zz_x;\nendmodule\n"

// keepsAfter reports whether the tokens of unclosedAfter all came out.
func keepsAfter(toks []Token) bool {
	got := strings.Join(texts(toks), " ")
	return strings.HasSuffix(got, "module m2 ; logic zz_x ; endmodule")
}

func TestUnclosedMacroCallKeepsWhatFollows(t *testing.T) {
	for _, tc := range []struct{ name, src string }{
		{"at the end", "`define INFO(a,b) $display(a,b)\nmodule m1;\n  initial begin\n    `INFO(\"x\", 1\n  end\nendmodule"},
		{"empty list", "`define INFO(a,b) $display(a,b)\n`INFO("},
		{"strings and comments", "`define INFO(a,b) $display(a,b)\n`INFO(\"a, )\", /* ) */ 1 // )\n, {b, (c)}\n"},
		{"over lines", "`define INFO(a,b) $display(a,b)\n`INFO(\"x\",\n  f(1,\n  2)\n"},
		{"opener left open", "`define INFO(a,b) $display(a,b)\n`INFO(x, [1\n"},
		{"in a macro body", "`define INFO(a,b) $display(a,b)\n`define B `INFO(\"x\", 1\n`B\n"},
		{"several", "`define INFO(a,b) $display(a,b)\n`INFO(1\n`INFO(2, (\n`INFO(3\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			toks, errs := pp(t, tc.src+unclosedAfter)
			if !keepsAfter(toks) {
				t.Errorf("what follows is lost: %v", texts(toks))
			}
			n := 0
			for _, e := range errs {
				if strings.HasPrefix(e.Message, "unterminated argument list") {
					n++
					if e.Clause != "22.5.1" {
						t.Errorf("clause %q", e.Clause)
					}
				}
			}
			if n == 0 {
				t.Errorf("no error: %+v", errs)
			}
		})
	}
}

// The use is passed through as written, at its own position, and the main
// loop reads on from its "(": a macro used in an argument is still expanded.
func TestUnclosedMacroCallPassesThroughAsWritten(t *testing.T) {
	src := "`define A(x) [x]\n`define ONE 1\nlogic a;\n  `A(`ONE, b\nlogic c;"
	toks, errs := pp(t, src)
	assertTexts(t, toks, "logic", "a", ";", "A", "(", "1", ",", "b", "logic", "c", ";")
	if toks[3].Kind != token.KindDirective || toks[3].Line != 3 || toks[3].Character != 2 {
		t.Errorf("the use: %+v", toks[3])
	}
	if toks[4].Line != 3 || toks[4].Character != 4 {
		t.Errorf("the '(': %+v", toks[4])
	}
	if len(errs) != 1 || errs[0].Line != 3 || errs[0].Character != 2 || errs[0].Clause != "22.5.1" {
		t.Errorf("errors: %+v", errs)
	}
}

// A use whose list closes, however far away and however it is laid out,
// expands as it always did.
func TestClosedMacroCallStillExpands(t *testing.T) {
	src := "`define P(a, b=2) a+b\n`P(\n  {x, (y)},\n  \"s, )\" /* ) */\n)\n`P(1\n// )\n)\n`P( , )"
	toks, errs := pp(t, src)
	if len(errs) != 0 {
		t.Fatalf("errors: %+v", errs)
	}
	assertTexts(t, toks, "{", "x", ",", "(", "y", ")", "}", "+", "\"s, )\"", "1", "+", "2", "+", "2")
}

func TestUnclosedDefineListKeepsWhatFollows(t *testing.T) {
	for _, tc := range []struct {
		name, src string
		line      int // of the error
	}{
		{"at the start", "`define F(a, b", 0},
		{"in the middle", "module m0;\nendmodule\n`define F(a, b\nmodule m1;\nendmodule", 2},
		{"continued", "`define F(a, \\\n  b \\\n  = (1\nmodule m1;\nendmodule", 0},
		{"default left open", "`define F(a = {1, b\nlogic q;", 0},
		{"empty", "`define F(", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			toks, errs := pp(t, tc.src+unclosedAfter+"`F(1, 2)\n")
			if !slices.Contains(texts(toks), "zz_x") {
				t.Errorf("what follows is lost: %v", texts(toks))
			}
			found := false
			for _, e := range errs {
				if e.Message == "define parameter list missing closing ')'" {
					found = true
					if e.Line != tc.line || e.Clause != "22.5.1" {
						t.Errorf("error %+v, want line %d", e, tc.line)
					}
				}
			}
			if !found {
				t.Errorf("no error: %+v", errs)
			}
			// Nothing is defined: the use after it passes through.
			if !slices.Contains(texts(toks), "F") {
				t.Errorf("F was defined: %v", texts(toks))
			}
			// The rest of the define's logical line is not source.
			for _, tok := range toks {
				if tok.Text == "a" || tok.Text == "b" {
					t.Errorf("the list leaked: %v", texts(toks))
					break
				}
			}
		})
	}
}

// A formal list closed on a later line, as opentitan writes
// (cip_base_vseq__tl_errors.svh), is read as before. LRM 22.2 has a
// directive on one line unless its clause says otherwise, and 22.5.1 speaks
// of a backslash-newline only for the macro text, so whether this is legal
// is not settled; slang accepts it too.
func TestDefineListClosedOnALaterLine(t *testing.T) {
	toks, errs := pp(t, "`define F(a,\n  b = 2) a+b\n`F(1)")
	if len(errs) != 0 {
		t.Fatalf("errors: %+v", errs)
	}
	assertTexts(t, toks, "1", "+", "2")
}

// neverCloses agrees with SplitBalancedArgs from every position.
func TestNeverClosesMatchesScan(t *testing.T) {
	for _, src := range []string{
		"", "(", ")", "( )", "a ( b ] c ) d )", "{ ( } ) )", "(* a ) *) )", "'{ [ ( ) ] }", "] } *) )",
		"( ( ) ", "[ ) ) )", "a , b ) ( c", "{ [ ( ( ] ) ) } )",
	} {
		checkNeverCloses(t, src)
	}
}

func checkNeverCloses(t *testing.T, src string) {
	t.Helper()
	p := newPreprocessor(nil)
	lexed := p.lexToTokens("x.sv", src)
	never := neverCloses(lexed)
	for i := 0; i <= len(lexed); i++ {
		_, _, closed := SplitBalancedArgs(lexed, i)
		if never[i] == closed {
			t.Fatalf("%q at %d: neverCloses says %v, the scan closed=%v", src, i, never[i], closed)
		}
	}
}

func FuzzNeverClosesMatchesScan(f *testing.F) {
	for _, s := range []string{"a ( b ] c ) d )", "{ ( } ) )", "(* a ) *) )", "'{ [ ( ) ] }", "( ( ) "} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		checkNeverCloses(t, src)
	})
}

// Each unclosed use reads on from its "(", so may meet the next: the file
// still costs time linear in its length.
func TestManyUnclosedListsAreFast(t *testing.T) {
	const n = 20000
	for name, src := range map[string]string{
		"calls":           "`define F(a) a\nmodule m;\n" + strings.Repeat("  initial `F(x, [\n", n),
		"nested calls":    "`define F(a) a\n" + strings.Repeat("`F( (", n),
		"defines":         strings.Repeat("`define F(a, b\n", n),
		"calls in a body": "`define F(a) a\n`define B `F(1 `F(2 `F(3\n" + strings.Repeat("`B\n", n),
	} {
		start := time.Now()
		pp(t, src)
		if d := time.Since(start); d > 10*time.Second {
			t.Errorf("%s: %v", name, d)
		}
	}
}
