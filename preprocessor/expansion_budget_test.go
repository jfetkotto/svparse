package preprocessor

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/token"
)

// formalUses is a macro using its formal n times, invoked with an n-token
// actual: n*n tokens from 4n of source.
func formalUses(n int) string {
	var b strings.Builder
	b.WriteString("`define M(x)")
	for range n {
		b.WriteString(" x")
	}
	b.WriteString("\nmodule m; `M(")
	for range n {
		b.WriteString(" a")
	}
	b.WriteString(") endmodule\n")
	return b.String()
}

// pasteChain is a macro body of n pastes between n+1 uses of x, joined into one
// identifier of n+1 copies of the actual.
func pasteChain(n int) string {
	var b strings.Builder
	b.WriteString("`define P(x) x")
	for range n {
		b.WriteString("``x")
	}
	b.WriteString("\nmodule m; logic `P(a); endmodule\n")
	return b.String()
}

func BenchmarkMacroFormalUses(b *testing.B) {
	for _, n := range []int{250, 500, 1000, 2000} {
		src := formalUses(n)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				Preprocess("t.sv", src, nil)
			}
		})
	}
}

// BenchmarkMacroFormalUsesOverBudget is formalUses past the default step
// budget: 25 million tokens, which the budget stops.
func BenchmarkMacroFormalUsesOverBudget(b *testing.B) {
	src := formalUses(5000)
	b.ReportAllocs()
	for b.Loop() {
		Preprocess("t.sv", src, nil)
	}
}

func BenchmarkMacroPasteChain(b *testing.B) {
	for _, n := range []int{1000, 2000, 4000, 8000} {
		src := pasteChain(n)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				Preprocess("t.sv", src, nil)
			}
		})
	}
}

// budgetRun preprocesses src with a step budget of maxSteps, returning the
// preprocessor so a test can read its counters.
func budgetRun(src string, maxSteps int) *preprocessor {
	p := newPreprocessor(nil)
	p.maxSteps = maxSteps
	p.including["t.sv"] = true
	p.pushFile("t.sv", src)
	p.run()
	return p
}

func budgetErrors(p *preprocessor) []Error {
	var out []Error
	for _, e := range p.errs {
		if strings.Contains(e.Message, "giving up") {
			out = append(out, e)
		}
	}
	return out
}

// allocated is the number of bytes f allocates.
func allocated(f func()) uint64 {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	f()
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}

// TestExpansionChargedAsBuilt: a formal used 1000 times with a 1000-token
// actual is a million tokens, which a budget of 100,000 stops before the
// expansion is built. The budget error is reported once, at the macro use,
// and what came before the use is kept.
func TestExpansionChargedAsBuilt(t *testing.T) {
	src := formalUses(1000)
	var p *preprocessor
	bytes := allocated(func() { p = budgetRun(src, 100_000) })
	errs := budgetErrors(p)
	if len(errs) != 1 {
		t.Fatalf("want one budget error, got %+v", p.errs)
	}
	use := strings.Index(src, "`M(")
	line := strings.Count(src[:use], "\n")
	char := use - strings.LastIndex(src[:use], "\n") - 1
	if e := errs[0]; e.Clause != "" || e.File != "t.sv" || e.Line != line || e.Character != char {
		t.Errorf("error at %s %d:%d clause %q, want t.sv %d:%d at the macro use and no clause", e.File, e.Line, e.Character, e.Clause, line, char)
	}
	// The whole expansion is a million tokens of 88 bytes; the source is 4 KB.
	if bytes > 4<<20 {
		t.Errorf("%d bytes allocated, want the expansion stopped at the budget", bytes)
	}
	if got := texts(p.output()); !reflect.DeepEqual(got, []string{"module", "m", ";"}) {
		t.Errorf("output before the use: %q", got)
	}
}

// TestExpansionWithinBudget: an expansion that fits the budget is built and
// read whole, and one step less is reported. An expanded token costs one
// step, to build it, and the seven tokens of the file read one each. For this
// single level of expansion the n*n tokens fit a budget of n*n+7, as they did
// when reading was what was charged; TestNestedExpansionSteps has the
// nested cases, which cost more.
func TestExpansionWithinBudget(t *testing.T) {
	const n = 300
	src := formalUses(n)
	full := budgetRun(src, maxPreprocessSteps)
	if len(full.errs) != 0 {
		t.Fatalf("errors: %+v", full.errs)
	}
	out := full.output()
	if len(out) != n*n+4 || out[3].Text != "a" || out[len(out)-1].Text != "endmodule" {
		t.Fatalf("%d tokens, want %d", len(out), n*n+4)
	}
	if full.steps != n*n+7 {
		t.Errorf("%d steps, want %d", full.steps, n*n+7)
	}
	if exact := budgetRun(src, full.steps); len(exact.errs) != 0 || len(exact.output()) != len(out) {
		t.Errorf("a budget of exactly %d steps: %+v", full.steps, exact.errs)
	}
	if short := budgetRun(src, full.steps-1); len(budgetErrors(short)) != 1 {
		t.Errorf("a budget of %d steps: %+v", full.steps-1, short.errs)
	}
}

// TestBudgetErrorAtSourceUse: the budget error is at the macro use written
// in the source, not inside the define body that used the macro going over
// it, as the self-reference error is. The budget is a limit of this tool, so
// the error cites no clause.
func TestBudgetErrorAtSourceUse(t *testing.T) {
	var nested strings.Builder
	nested.WriteString("`define M(x) x x x x\n`define O `M(")
	for range 30_000 {
		nested.WriteString(" a")
	}
	nested.WriteString(")\nmodule m;\n  `O\nendmodule\n")

	var exp strings.Builder
	exp.WriteString("`define L0 x\n")
	for i := 1; i <= 30; i++ {
		fmt.Fprintf(&exp, "`define L%d `L%d `L%d\n", i, i-1, i-1)
	}
	exp.WriteString("module m;\n  `L30\nendmodule\n")

	for name, src := range map[string]string{"nested": nested.String(), "exponential": exp.String()} {
		var p *preprocessor
		bytes := allocated(func() { p = budgetRun(src, 100_000) })
		errs := budgetErrors(p)
		if len(errs) != 1 {
			t.Errorf("%s: want one budget error, got %+v", name, p.errs)
			continue
		}
		lines := strings.Split(src, "\n")
		line := len(lines) - 3 // the use, before "endmodule" and the empty last line
		if e := errs[0]; e.File != "t.sv" || e.Line != line || e.Character != 2 || e.Clause != "" {
			t.Errorf("%s: error at %s %d:%d clause %q, want t.sv %d:2 (%q) and no clause", name, e.File, e.Line, e.Character, e.Clause, line, lines[line])
		}
		if bytes > 32<<20 {
			t.Errorf("%s: %d bytes allocated", name, bytes)
		}
	}
}

// TestNestedExpansionSteps pins how nested expansion is charged: each level
// that copies an actual is charged for the copy, so an N-token actual passed
// through d levels costs about (d+1)*N steps, and an actual an outer
// expansion builds is charged even when the macro it is given to never uses
// it. Devel charged only what the main loop read, which skipped arguments.
// The output is the same either way.
func TestNestedExpansionSteps(t *testing.T) {
	act := strings.Repeat(" a", 1000)
	twice := strings.Repeat("a", 2000)
	for _, c := range []struct {
		name, src string
		steps     int
		out       string
	}{
		// 2000 built, and the 7 tokens of the file read.
		{"direct", "`define M(x) x x\nmodule m; `M(" + act + ") endmodule\n", 2007, twice},
		// The 1003 tokens of `U(...) built by `O, and 8 read.
		{"unused", "`define U(x)\n`define O `U(" + act + ")\nmodule m; `O endmodule\n", 1011, ""},
		// `B(...) and `C(...) built, 1003 each, 2000 built by `C, and 9 read.
		{"through", "`define A(x) `B(x)\n`define B(x) `C(x)\n`define C(x) x x\nmodule m; `A(" + act + ") endmodule\n", 4015, twice},
	} {
		p := budgetRun(c.src, maxPreprocessSteps)
		var got strings.Builder
		for _, tok := range p.output() {
			got.WriteString(tok.Text)
		}
		if want := "modulem;" + c.out + "endmodule"; len(p.errs) != 0 || got.String() != want {
			t.Errorf("%s: output %d bytes, errors %+v", c.name, got.Len(), p.errs)
		}
		if p.steps != c.steps {
			t.Errorf("%s: %d steps, want %d", c.name, p.steps, c.steps)
		}
	}
}

// relexBomb pastes an escaped name to a string literal of words at each of
// uses places: each paste relexes into about one token per word, which the
// expansion's size did not count.
func relexBomb(uses, words int) string {
	var b strings.Builder
	b.WriteString("`define M(x,y)")
	for range uses {
		b.WriteString(" x``y")
	}
	b.WriteString("\nmodule m; `M(\\e , \"")
	for range words {
		b.WriteString("a ")
	}
	b.WriteString("\\\\\") endmodule\n")
	return b.String()
}

// TestRelexedPasteCharged: the tokens a relexed paste makes are charged as
// they are made, so 2000 pastes of 2000 words (four million tokens) stop at
// a budget of 100,000, at the macro use, with what was built bounded by the
// budget and one paste.
func TestRelexedPasteCharged(t *testing.T) {
	src := relexBomb(2000, 2000)
	var p *preprocessor
	bytes := allocated(func() { p = budgetRun(src, 100_000) })
	errs := budgetErrors(p)
	if len(errs) != 1 {
		t.Fatalf("want one budget error, got %d steps, %d tokens, %+v", p.steps, len(p.output()), p.errs)
	}
	use := strings.Index(src, "`M(")
	line := strings.Count(src[:use], "\n")
	char := use - strings.LastIndex(src[:use], "\n") - 1
	if e := errs[0]; e.File != "t.sv" || e.Line != line || e.Character != char {
		t.Errorf("error at %s %d:%d, want t.sv %d:%d", e.File, e.Line, e.Character, line, char)
	}
	if p.steps > 100_000+2002 {
		t.Errorf("%d steps, want the budget and at most one paste more", p.steps)
	}
	// About 900 bytes a step (the tokens, their slices' growth, and lexing
	// each paste's text); all four million tokens would be ten times this.
	if bytes > 256<<20 {
		t.Errorf("%d bytes allocated", bytes)
	}
}

// TestRelexedPasteWithinBudget: within the budget a relexed paste gives the
// tokens its text lexes to, at each use, and is charged one step for each
// token made.
func TestRelexedPasteWithinBudget(t *testing.T) {
	const uses, words = 50, 40
	src := relexBomb(uses, words)
	lit := `\e"` + strings.Repeat("a ", words) + `\\"`
	lexed := newPreprocessor(nil).lexToTokens("x", lit)
	want := []string{"module", "m", ";"}
	for range uses {
		for _, tok := range lexed[:len(lexed)-1] {
			want = append(want, tok.Text)
		}
	}
	want = append(want, "endmodule")
	p := budgetRun(src, maxPreprocessSteps)
	if got := texts(p.output()); len(p.errs) != 0 || !reflect.DeepEqual(got, want) {
		t.Fatalf("errors %+v\n got  %q\n want %q", p.errs, got, want)
	}
	// The body's 3 tokens a use, the relexed tokens beyond one, and the 7
	// tokens of the file.
	if steps := uses*3 + uses*(len(lexed)-2) + 7; p.steps != steps {
		t.Errorf("%d steps, want %d", p.steps, steps)
	}
}

// TestDefaultArgumentChargedAsBuilt: a default actual is copied for each use
// of its formal, and that is charged too, before it is built.
func TestDefaultArgumentChargedAsBuilt(t *testing.T) {
	var b strings.Builder
	b.WriteString("`define D(x=")
	for range 1000 {
		b.WriteString(" a")
	}
	b.WriteString(")")
	for range 1000 {
		b.WriteString(" x")
	}
	b.WriteString("\n`D()\n")
	src := b.String()
	var p *preprocessor
	bytes := allocated(func() { p = budgetRun(src, 100_000) })
	if len(budgetErrors(p)) != 1 {
		t.Fatalf("errors %+v", p.errs)
	}
	if bytes > 4<<20 {
		t.Errorf("%d bytes allocated, want the expansion stopped at the budget", bytes)
	}
}

// TestIncludePathOverBudget: a macro that names an `include path and goes
// over the budget stops preprocessing with the one budget error.
func TestIncludePathOverBudget(t *testing.T) {
	src := strings.Replace(formalUses(1000), "module m; `M(", "`include `M(", 1)
	p := budgetRun(src, 100_000)
	if len(p.errs) != 1 || len(budgetErrors(p)) != 1 {
		t.Fatalf("errors %+v", p.errs)
	}
}

// TestPasteChainLinear: resolving a chain of pastes allocates in proportion
// to its length. Rescanning and rebuilding the expansion per paste made
// eight times the pastes cost sixty-four times the bytes.
func TestPasteChainLinear(t *testing.T) {
	run := func(n int) uint64 {
		return allocated(func() {
			toks, errs := Preprocess("t.sv", pasteChain(n), nil)
			if len(errs) != 0 || len(toks) != 7 || len(toks[4].Text) != n+1 {
				t.Fatalf("n=%d: %d tokens, errors %+v", n, len(toks), errs)
			}
		})
	}
	small, large := run(500), run(4000)
	if large > 16*small {
		t.Errorf("500 pastes: %d bytes, 4000: %d bytes; want about eight times", small, large)
	}
}

// TestPastedCommentsLinear: many pasted comment openers with no close are
// searched for one once, not once per opener.
func TestPastedCommentsLinear(t *testing.T) {
	run := func(n int) uint64 {
		var b strings.Builder
		b.WriteString("`define C(x)")
		for range n {
			b.WriteString(" /``* x")
		}
		b.WriteString("\n`C(a)\n")
		src := b.String()
		return allocated(func() { Preprocess("t.sv", src, nil) })
	}
	small, large := run(500), run(4000)
	if large > 16*small {
		t.Errorf("500 openers: %d bytes, 4000: %d bytes; want about eight times", small, large)
	}
}

// pasteCases are bodies whose pastes go every way mergeTokenPaste has.
var pasteCases = []string{
	"a``b", "a``b``c", "``a", "a``", "``", "````", "a````b", "a`` ``b",
	"x``.y", "q``.value", "`m_``T``_resize", ",``x``}", "a``1", "1``a",
	"/``* t *``/ z", "/``* t", "/``* /``* t *``/ z *``/", "/````* t *``/",
	"a``\"s\"", "`\"a``b`\"", "'``h1", "a``/``*``b",
	"a``b``1``$``.``c``d", "`m``a``b``+``c", "a``b````c``d", "a``b``é``c",
	"a``4K z", "```u", "```m``b", "````u", "```m", "7``'(a)", ")``'h``1", "8``'h``1", "3``'1", "a``'``b", "``a\r0", "`m``4K``b", "`u``a", "a```u``b", "`u(a)``b", "x``4K``.4K", "a```m```u", "A``0```A", "a``4K`m", "`u````x``y", "`u````",
}

// FuzzMergeTokenPasteMatchesQuadratic holds the one-pass mergeTokenPaste to
// the rescan-per-paste version it replaced, token for token. A name that
// starts with u is a macro.
func FuzzMergeTokenPasteMatchesQuadratic(f *testing.F) {
	for _, c := range pasteCases {
		f.Add(c)
	}
	f.Fuzz(func(t *testing.T, body string) {
		lexed := newPreprocessor(nil).lexToTokens("t.sv", body)
		if n := len(lexed); n > 0 && lexed[n-1].Kind == token.KindEOF {
			lexed = lexed[:n-1]
		}
		laidOut := func() []Token {
			toks := append([]Token(nil), lexed...)
			for i := range toks {
				toks[i].layout = bodyLayout(lexed, i)
			}
			return toks
		}
		isUse := func(name string) bool { return strings.HasPrefix(name, "u") }
		want := quadraticMergeTokenPaste(laidOut(), isUse)
		got, _ := mergeTokenPaste(laidOut(), isUse, func(int) bool { return true })
		if len(want) == 0 && len(got) == 0 {
			return
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%q:\n got  %+v\n want %+v", body, got, want)
		}
		checkMerged(t, body, laidOut(), got, isUse)
	})
}

// checkMerged holds a merge to what a paste is, not to how it is resolved, as
// quadraticMergeTokenPaste would share a fault in that: a paste adds and drops
// no text but its own, and a macro use beside one stays a use (LRM 22.5.1).
func checkMerged(t *testing.T, body string, in, got []Token, isUse func(string) bool) {
	t.Helper()
	spell := func(toks []Token) (text string, uses []string) {
		var b strings.Builder
		for _, tok := range toks {
			if tok.Kind == token.KindDirective {
				b.WriteByte('`')
				if isUse(tok.Text) {
					uses = append(uses, tok.Text)
				}
			}
			if tok.Kind != token.KindPaste {
				b.WriteString(tok.Text)
			}
		}
		// White space in a token is dropped where a paste makes that several.
		return strings.Join(strings.Fields(b.String()), ""), uses
	}
	text, uses := spell(in)
	for _, gone := range []string{"/*", "//", "``", "'{"} {
		// A comment a paste makes goes, and so does a paste it makes; and the
		// lexer drops the size of "8'{" (docs/roadmap.md).
		if strings.Contains(text, gone) {
			return
		}
	}
	gotText, gotUses := spell(got)
	if gotText != text {
		t.Fatalf("%q: merged to %q, want the text %q", body, gotText, text)
	}
	for _, u := range gotUses {
		if len(uses) > 0 && uses[0] == u {
			uses = uses[1:]
		}
	}
	if len(uses) != 0 {
		t.Fatalf("%q: the use of %s is no use any more", body, uses[0])
	}
}

// TestPasteBeforeUse: a macro use after a paste with nothing on its left is
// still a use.
func TestPasteBeforeUse(t *testing.T) {
	use := Token{Token: token.Token{Kind: token.KindDirective, Text: "u"}}
	paste := Token{Token: token.Token{Kind: token.KindPaste, Text: "``"}}
	got, _ := mergeTokenPaste([]Token{paste, use}, func(string) bool { return true }, func(int) bool { return true })
	if len(got) != 1 || got[0].Kind != token.KindDirective {
		t.Errorf("a paste before a use gave %+v", got)
	}
	// Not a name, so that the parser reports the macro as undefined.
	out, _ := Preprocess("t.sv", "`define J(a, b) a``b\n`J(, `NOPE)", nil)
	if len(out) != 1 || out[0].Kind != token.KindDirective || out[0].Text != "NOPE" {
		t.Errorf("an undefined macro after an empty formal gave %+v", out)
	}
}

// quadraticMergeTokenPaste is mergeTokenPaste written as one scan and one
// rebuilt slice per paste, to hold the one-pass version to it.
func quadraticMergeTokenPaste(toks []Token, isUse func(string) bool) []Token {
	for {
		idx := -1
		for i, t := range toks {
			if t.Kind == token.KindPaste {
				idx = i
				break
			}
		}
		if idx == -1 {
			return toks
		}

		haveLeft := idx > 0
		haveRight := idx+1 < len(toks)

		if haveRight && (toks[idx+1].Kind == token.KindPaste || toks[idx+1].layout&spaced != 0) {
			toks = append(append([]Token(nil), toks[:idx]...), toks[idx+1:]...)
			continue
		}

		if end, ok := quadraticPastedComment(toks, idx); ok {
			// "/``* text *``/" pastes a comment together (common_cells'
			// synopsys pragmas): it and everything in it go.
			toks = append(append([]Token(nil), toks[:idx-1]...), toks[end:]...)
			continue
		}

		if haveLeft && haveRight && (toks[idx+1].Kind == token.KindDirective || toks[idx-1].Kind == token.KindDirective && isUse(toks[idx-1].Text)) {
			toks = append(append([]Token(nil), toks[:idx]...), toks[idx+1:]...)
			toks[idx].layout = laid | pasted
			continue
		}

		if !haveLeft && haveRight && toks[idx+1].Kind == token.KindDirective {
			toks = toks[1:]
			continue
		}

		rest := idx + 1
		if haveRight {
			rest = idx + 2
		}
		var merged []Token
		merged = append(merged, toks[:idx]...)
		if haveLeft {
			merged = merged[:len(merged)-1] // the left neighbor is folded into the merged token below, not kept separately
		}

		if haveLeft || haveRight {
			var base Token
			leftText, rightText := "", ""
			if haveLeft {
				base = toks[idx-1]
				leftText = toks[idx-1].Text
			}
			if haveRight {
				rightText = toks[idx+1].Text
				if !haveLeft {
					base = toks[idx+1] // no left neighbor -- fall back to the right one for position/kind
				}
			}
			joined := base
			joined.Text = leftText + rightText
			joined.Joined = base.Joined || haveLeft && haveRight
			if looksLikeIdentifier(joined.Text) {
				// Pasting onto a macro use ("`m_``TYPE``_resize") names a
				// macro, which is then expanded; anything else is an
				// identifier.
				if !haveLeft || base.Kind != token.KindDirective {
					joined.Kind = token.KindIdent
				}
				for rest < len(toks) && toks[rest].Kind != token.KindPaste && toks[rest].Kind != token.KindDirective && toks[rest].layout&spaced == 0 && identifierTail(toks[rest].Text) {
					joined.Text += toks[rest].Text
					joined.Joined = true
					rest++
				}
				merged = append(merged, joined)
			} else {
				if base.Kind == token.KindDirective {
					joined.Text = "`" + joined.Text
				}
				pieces := relexPasted(joined)
				if haveLeft && haveRight && startsAtTick(toks[idx-1], toks[idx+1]) ||
					haveLeft && haveRight && base.Kind == token.KindDirective && len(pieces) == 1 ||
					len(pieces) == 2 && pieces[0].Text == leftText && pieces[1].Text == rightText {
					pieces = []Token{toks[idx-1], toks[idx+1]}
					pieces[1].layout = laid | pasted
				}
				merged = append(merged, pieces...)
			}
		}

		merged = append(merged, toks[rest:]...)
		toks = merged
	}
}

// pastedComment reports whether the paste toks[idx] joins "/" and "*" into the
// start of a comment closed by a later "*" pasted to "/", and returns the index
// just past that closing "/".
func quadraticPastedComment(toks []Token, idx int) (int, bool) {
	if idx == 0 || idx+1 >= len(toks) || toks[idx-1].Text != "/" || toks[idx+1].Text != "*" {
		return 0, false
	}
	for j := idx + 2; j+2 < len(toks); j++ {
		if toks[j].Text == "*" && toks[j+1].Kind == token.KindPaste && toks[j+2].Text == "/" {
			return j + 3, true
		}
	}
	return 0, false
}
