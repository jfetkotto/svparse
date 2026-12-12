package preprocessor

import (
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/token"
)

func TestTokenPasteJoinsIdentifiers(t *testing.T) {
	toks, errs := pp(t, "`define JOIN(a,b) a``b\n`JOIN(foo,bar)")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
	assertTexts(t, toks, "foobar")
	if toks[0].Kind != token.KindIdent {
		t.Fatalf("expected pasted token to be an identifier, got %v", toks[0].Kind)
	}
}

func TestTokenPasteChain(t *testing.T) {
	toks, errs := pp(t, "`define JOIN3(a,b,c) a``b``c\n`JOIN3(x,y,z)")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
	assertTexts(t, toks, "xyz")
}

func TestTokenPasteAtBodyStartIsDropped(t *testing.T) {
	toks, errs := pp(t, "`define PFX(a) ``a\n`PFX(foo)")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
	assertTexts(t, toks, "foo")
}

func TestTokenPasteAtBodyEndIsDropped(t *testing.T) {
	toks, errs := pp(t, "`define SFX(a) a``\n`SFX(foo)")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
	assertTexts(t, toks, "foo")
}

func TestStringizeWrapsExpandedArgument(t *testing.T) {
	toks, errs := pp(t, "`define MSG(x) `\"x`\"\n`MSG(hello)")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
	if len(toks) != 1 {
		t.Fatalf("expected 1 token, got %+v", toks)
	}
	if toks[0].Kind != token.KindStringLiteral {
		t.Fatalf("expected a string literal, got %v", toks[0].Kind)
	}
	if toks[0].Text != `"hello"` {
		t.Fatalf("expected stringized text %q, got %q", `"hello"`, toks[0].Text)
	}
}

func TestStringizeWrapsMultipleTokens(t *testing.T) {
	// A gap in the body between the `" ... `" delimiters becomes one space
	// (see mergeStringize's doc comment).
	toks, errs := pp(t, "`define MSG(x) `\"value is x`\"\n`MSG(WIDTH)")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
	if len(toks) != 1 || toks[0].Kind != token.KindStringLiteral {
		t.Fatalf("expected 1 string literal, got %+v", toks)
	}
	if toks[0].Text != `"value is WIDTH"` {
		t.Fatalf("unexpected stringized text: %q", toks[0].Text)
	}
}

func TestPasteAndStringizeOutsideMacroBodyIsAnError(t *testing.T) {
	_, errs := pp(t, "logic a``b;")
	if len(errs) == 0 {
		t.Fatalf("expected an error for a stray `` outside any macro body")
	}
}

// TestTokenPasteBesideWhiteSpace keeps tokens apart where white space is
// written beside a paste (LRM 22.5.1), as black-parrot's
// localparam declarations do, with white space before the paste that builds
// each name.
func TestTokenPasteBesideWhiteSpace(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want []string
	}{
		{"`define W(n) localparam ``n``_width = 1\n`W(fwd)", []string{"localparam", "fwd_width", "=", "1"}},
		{"`define W(n) n`` _width\n`W(fwd)", []string{"fwd", "_width"}},
		{"`define W(n) x_ ``n\n`W(fwd)", []string{"x_", "fwd"}},
		{"`define W(n) x_``n``_y\n`W(fwd)", []string{"x_fwd_y"}},
	} {
		toks, errs := pp(t, tc.src)
		if len(errs) != 0 {
			t.Fatalf("%q: unexpected errors: %+v", tc.src, errs)
		}
		assertTexts(t, toks, tc.want...)
	}
}

// TestTokenPasteMakingSeveralTokens reads pasted text as source: UVM pastes a
// queue name to ".value", a member select (LRM 22.5.1).
func TestTokenPasteMakingSeveralTokens(t *testing.T) {
	toks, errs := pp(t, "`define Q(n) n``.value\n`define G(n, i) n``.value[i]\n`Q(rq).size() `G(rq, k)")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
	assertTexts(t, toks, "rq", ".", "value", ".", "size", "(", ")", "rq", ".", "value", "[", "k", "]")
	if toks[0].Kind != token.KindIdent || toks[2].Kind != token.KindIdent {
		t.Errorf("pieces should be identifiers: %+v", toks[:3])
	}
}

// TestStringizeWithQuotes stringizes text holding single quotes without a
// lexer error, as UVM's callback macros quote 'METHOD'. (Spacing around a
// substituted argument is approximate; see mergeStringize.)
func TestStringizeWithQuotes(t *testing.T) {
	toks, errs := pp(t, "`define T(M) `\"run 'M' now`\"\n`T(go)")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
	if len(toks) != 1 || toks[0].Kind != token.KindStringLiteral || !strings.HasPrefix(toks[0].Text, "\"run '") || !strings.Contains(toks[0].Text, "go") {
		t.Fatalf("got %+v", toks)
	}
}

// TestPasteOntoMacroUse pastes onto a macro use to name another macro, which
// is then expanded, as UVM's "`m_uvm_“TYPE“_resize(ARG, n)" does.
func TestPasteOntoMacroUse(t *testing.T) {
	toks, errs := pp(t, "`define m_int_set(A, N) A = N;\n`define m_set(T, A, N) `m_``T``_set(A, N)\n`m_set(int, x, 3)")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
	assertTexts(t, toks, "x", "=", "3", ";")
}

// TestPastedComment drops a comment a macro pastes together from "/" and "*"
// and closes the same way, as common_cells' flip-flop macros write synopsys
// pragmas.
func TestPastedComment(t *testing.T) {
	toks, errs := pp(t, "`define FF(q, d, clr) /``* synopsys sync_set_reset `\"clr`\" *``/ q <= d;\n`FF(a, b, c)")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
	assertTexts(t, toks, "a", "<=", "b", ";")
}

// TestDefineBodyAfterBlockComment keeps a define's body going past a block
// comment whose lines end in backslashes the comment holds as text, as
// black-parrot's interface macros are written.
func TestDefineBodyAfterBlockComment(t *testing.T) {
	toks, errs := pp(t, "`define D(w) \\\n  /* \\\n   * note \\\n   */ \\\n  logic [w:0] \\\n  x;\n`D(3)")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
	assertTexts(t, toks, "logic", "[", "3", ":", "0", "]", "x", ";")
}

// TestPasteMacroUseBetweenPunctuation pastes an argument that is a macro use
// between punctuation, as black-parrot's instruction macros do: the use is
// still expanded.
func TestPasteMacroUseBetweenPunctuation(t *testing.T) {
	toks, errs := pp(t, "`define OPC 7\n`define it(op, f3) {f3,``op``}\n`it(`OPC, 1)")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
	assertTexts(t, toks, "{", "1", ",", "7", "}")
}

// TestMacroUseInOwnArgument expands a macro used in an argument of the same
// macro, as bsg_defines' `BSG_MAX nests (LRM 22.5.1), while a macro whose
// body reaches itself, directly or through another, still stops.
func TestMacroUseInOwnArgument(t *testing.T) {
	toks, errs := pp(t, "`define MAX(x,y) ((x)>(y)?(x):(y))\n`define W(a) `MAX(a,`MAX(2,3))\n`W(4)")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
	for _, tk := range toks {
		if tk.Text == "MAX" {
			t.Fatalf("MAX left unexpanded: %v", texts(toks))
		}
	}
	toks, _ = pp(t, "`define A `B a\n`define B `A b\n`A")
	if len(toks) > 10 {
		t.Errorf("mutual recursion did not stop: %v", texts(toks))
	}
}

// TestStringizeKeepsBodySpacing checks that a stringized body keeps the body's
// gaps between tokens, an argument taking the gap before its formal, and that
// an argument's own leading and trailing white space is dropped (LRM 22.5.1).
func TestStringizeKeepsBodySpacing(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"`define P(d, f) `\"d/f`\"\n`P(base, x.svh   )", `"base/x.svh"`},
		{"`define P(d, f) `\"d / f`\"\n`P( base ,x.svh)", `"base / x.svh"`},
		{"`define S(x) `\"x`\"\n`S( a+b )", `"a+b"`},
		{"`define S(x) `\"x`\"\n`S(a  +  b)", `"a + b"`},
		{"`define G(a) `\" a `\"\n`G(1)", `" 1 "`},
		{"`define Q(a) `\"pre_``a``_post`\"\n`Q(mid)", `"pre_mid_post"`},
	} {
		toks, errs := pp(t, tc.src)
		if len(errs) != 0 || len(toks) != 1 || toks[0].Text != tc.want {
			t.Errorf("%q: got %+v %+v, want %s", tc.src, toks, errs, tc.want)
		}
	}
}
