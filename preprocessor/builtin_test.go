package preprocessor

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/token"
)

func TestFileAndLineDirectives(t *testing.T) {
	toks, errs := Preprocess("a.sv", "x\n`__FILE__ `__LINE__\n", nil)
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
	assertTexts(t, toks, "x", `"a.sv"`, "2")
	if toks[1].Kind != token.KindStringLiteral || toks[2].Kind != token.KindIntLiteral {
		t.Errorf("kinds: %v %v", toks[1].Kind, toks[2].Kind)
	}
}

func TestCoverageConstantsArePredefined(t *testing.T) {
	toks, errs := Preprocess("a.sv", "`SV_COV_TOGGLE", nil)
	if len(errs) != 0 || len(toks) != 1 || toks[0].Kind != token.KindIntLiteral {
		t.Fatalf("got %v, %+v", texts(toks), errs)
	}
	// A definition of the same name wins.
	toks, _ = Preprocess("a.sv", "`define SV_COV_TOGGLE 99\n`SV_COV_TOGGLE", nil)
	assertTexts(t, toks, "99")
}

func TestStringizeEscapedQuote(t *testing.T) {
	src := "`define msg(x,y) `\"x: `\\`\"y`\\`\"`\"\n`msg(left,right)"
	toks, errs := Preprocess("a.sv", src, nil)
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
	if len(toks) != 1 || toks[0].Kind != token.KindStringLiteral {
		t.Fatalf("got %v", texts(toks))
	}
}

// A backslash and a quote inside stringized text are an escaped quote (LRM
// 22.5.1): the escape must not run on into the closing quote, as an escaped
// identifier would, as svunit's fail macros write it.
func TestStringizeWithBackslashQuote(t *testing.T) {
	src := "`define f(x) $display(`\"\\\"%s\\\" == \\\"%s\\\"`\", x)\n`f(q);"
	toks, errs := Preprocess("a.sv", src, nil)
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
	assertTexts(t, toks, "$display", "(", `"\"%s\" == \"%s\""`, ",", "q", ")", ";")
}

func TestStringizeKeepsTouchingTokensTogether(t *testing.T) {
	toks, _ := Preprocess("a.sv", "`define s(x) `\"x`\"\n`s(a.b c)", nil)
	assertTexts(t, toks, `"a.b c"`)
}

func TestBeginKeywordsDemotesNewerKeywords(t *testing.T) {
	src := "`begin_keywords \"1364-2001\"\nreg logic;\n`end_keywords\nlogic y;"
	toks, errs := Preprocess("a.sv", src, nil)
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
	assertTexts(t, toks, "reg", "logic", ";", "logic", "y", ";")
	want := []token.Kind{token.KindKeyword, token.KindIdent, token.KindSemi, token.KindKeyword, token.KindIdent, token.KindSemi}
	for i, k := range want {
		if toks[i].Kind != k {
			t.Errorf("token %d %q: kind %v, want %v", i, toks[i].Text, toks[i].Kind, k)
		}
	}
}

func TestBeginKeywordsSystemVerilogVersionKeepsKeywords(t *testing.T) {
	toks, _ := Preprocess("a.sv", "`begin_keywords \"1800-2017\"\nlogic\n`end_keywords", nil)
	if len(toks) != 1 || toks[0].Kind != token.KindKeyword {
		t.Fatalf("got %v", toks)
	}
}

// An actual argument that is empty takes the formal's default (LRM 22.5.1),
// in "`D()" as well as in the middle of a list.
func TestEmptyActualTakesDefault(t *testing.T) {
	for _, c := range []struct {
		call string
		want []string
	}{
		{"`D()", []string{"5", "+", "2"}},
		{"`D(,3)", []string{"5", "+", "3"}},
		{"`D(1,)", []string{"1", "+", "2"}},
		{"`D(1,3)", []string{"1", "+", "3"}},
		{"`N()", []string{"+"}}, // no default: nothing is substituted
	} {
		toks, errs := Preprocess("a.sv", "`define D(a=5, b=2) a + b\n`define N(a, b) a + b\n"+c.call, nil)
		if len(errs) != 0 && c.call != "`N()" {
			t.Errorf("%s: unexpected errors: %+v", c.call, errs)
		}
		assertTexts(t, toks, c.want...)
	}
}

// A keyword may name a macro, as designs do for "assert" and "assume"; a
// compiler directive may not (LRM 22.5.1).
func TestKeywordAsMacroName(t *testing.T) {
	toks, errs := Preprocess("a.sv", "`define assert(c) chk(c)\n`define begin x\n`assert(a);", nil)
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
	assertTexts(t, toks, "chk", "(", "a", ")", ";")
	if _, errs := Preprocess("a.sv", "`define ifdef x\n", nil); len(errs) == 0 {
		t.Error("a directive name was accepted as a macro name")
	}
}
