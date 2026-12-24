package preprocessor

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/token"
)

// expansionCases are macro texts whose tokens come from several places, with
// the text they expand to (LRM 22.5.1). Tokens are compared, one space apart.
var expansionCases = []struct{ name, src, want string }{
	// A macro use in an actual is expanded after substitution, and `` then
	// joins what the use gives.
	{"use pasted before", "`define P pre\n`define J(a) a``_x\n`J(`P)", "pre_x"},
	{"use pasted after", "`define P pre\n`define J(a) x_``a\n`J(`P)", "x_pre"},
	{"use between", "`define P pre\n`define J(a) x_``a``_y\n`J(`P)", "x_pre_y"},
	{"through two macros", "`define PREFIX generic\n`define EXPAND(p, n) p``_``n\n`define NAME(n) `EXPAND(`PREFIX, n)\n`NAME(and2)", "generic_and2"},
	{"use with arguments", "`define P(z) z\n`define J(a) a``_x\n`J(`P(pre))", "pre_x"},
	{"use in the body", "`define P(z) z\n`define J(a) `P(a)``_x\n`J(pre)", "pre_x"},
	{"itself in its argument", "`define J(a) a``_x\n`J(`J(`J(q)))", "q_x_x_x"},
	{"only the ends join", "`define P a b\n`define J(a) x``a``y\n`J(`P)", "xa by"},
	{"both names defined", "`define P pre\n`define P_x other\n`define J(a) a``_x\n`J(`P)", "pre_x"},
	{"empty use", "`define E\n`define J(a) x``a``z q a``z\n`J(`E)", "xz q z"},
	{"argument joined first", "`define I(n) m_``n\n`define J(a) `I(a``_z)\n`define P k\n`J(`P)", "m_k_z"},
	{"a macro name is still built", "`define m_a yy\n`define J(a) `m_``a\n`J(a)", "yy"},

	// Without a paste: slang and Verilator join these too.
	{"text against a use", "`define M1 _v\n`define M2(ARG) foo`M1``ARG\n`M2(2)", "foo_v2"},
	{"text after a use", "`define F(a) a\nfoo`F(_z)_k foo `F(_z) _k", "foo_z_k foo _z _k"},
	{"two uses", "`define F foo\n`F`F `F `F", "foofoo foo foo"},
	{"a keyword", "`define M mod\n`define J(a) a``ule\n`J(`M)", "module"},
	{"a time literal", "`define NS ns\n10`NS", "10ns"},
	{"nothing to join", "`define M -1\n`define N 4\na`M `N'h3 `N`M", "a - 1 4 'h3 4 - 1"},
	{"a directive between", "`define A a\n`A`undef B\nb", "a b"},

	{"actual of several tokens", "`define J(a) size``a v_``a``_x\n`J(4K)", "size4K v_4K_x"},

	// A formal replaced by nothing leaves its white space.
	{"white space before a run of pastes", "`define J(a) `\"x ````a`\"\n`J(b)", `"x b"`},
	{"empty actual before white space", "`define J(a) x``a y z a``w\n`J()", "x y z w"},

	// The name of a nested `define is text like any other, and the directive
	// ends at the new line of the macro text it is written in, wherever its
	// tokens come from.
	{"define of a formal", "`define D(N) `define N 5\n`D(FOO)\n`FOO", "5"},
	{"define of a pasted name", "`define D(N) `define N``_t 5\n`D(FOO)\n`FOO_t", "5"},
	{"define with parameters", "`define D(N) `define N(x) x+N\n`D(FOO)\n`FOO(3)", "3 + FOO"},
	{"object-like define of a formal", "`define D(N) `define N (x)\n`D(FOO)\n`FOO", "( x )"},
	{"define ends at its line", "`define D(N, V) \\\n  `define N V \\\n  a V\n`D(FOO, 7)\nb `FOO", "a 7 b 7"},
	{"define text of several lines", "`define D(N) `define foo N \\\nz\n`D(p\nq)\n`foo", "z p q"},
	{"define in an actual", "`define W(x) x\n`W(`define X 1\ny)\n`X", "y 1"},
	{"continued define in an actual", "`define W(x) x\n`W(`define X 1 \\\n + 2\ny)\n`X", "y 1 + 2"},
	{"define after an empty formal", "`define D(A) `define foo 1 \\\nA `define bar 2 \\\ny\n`D()\n`foo `bar", "y 1 2"},
	{"undef and ifndef of a formal", "`define D(A, C) \\\n `undef C \\\n `ifndef A \\\n `define C \\\n `endif\n`D(NOPE, FLAG)\n`ifdef FLAG\nok\n`endif", "ok"},
	{"condition of formals", "`define D(A, B) `ifdef (A && B) \\\nyes \\\n`else \\\nno \\\n`endif\n`define P\n`define Q\n`D(P, Q) `D(P, R)", "yes no"},
	{"nested defines using each other", "`define O(n) \\\n `define I(x) (x + n) \\\n `define J `I(2) * `I(3) \\\n `J\n`O(4)", "( 2 + 4 ) * ( 3 + 4 )"},
	{"another directive", "`define T(A) `timescale A\n`T(1ns/1ps)\nx", "x"},

	// `` in an escaped identifier delimits tokens; white space ends the name.
	{"formal in an escaped name", "`define I(N) \\inst_``N ();\n`I(a)", `\inst_a ( ) ;`},
	{"more of the escaped name", "`define I(N) \\q_``N``_y[0] z\n`I(a)", `\q_a_y[0] z`},
	{"actual of several tokens in one", "`define I(N) \\q_``N z\n`I(a.b[0])", `\q_a.b[0] z`},
	{"empty actual in one", "`define I(N) \\q_``N z\n`I()", `\q_ z`},
	{"escaped name that is a formal", "`define I(N) \\N z\n`I(a)", "a z"},
	{"no paste, no formal", "`define I(N) \\x.N \\x_N \n`I(a)", `\x.N \x_N`},
	{"in a string", "`define S(A) `\"\\n``A`\"\n`S(k)", `"\nk"`},
	// Not settled by the LRM, and the tools differ: left as written.
	{"use in an escaped name", "`define P pre\n`define I(N) \\q_``N z\n`I(`P)", "\\q_``N z"},
	{"escaped formal, long actual", "`define I(N) \\N z\n`I(a.b)", `\N z`},
}

func TestExpansionLayout(t *testing.T) {
	for _, tc := range expansionCases {
		toks, errs := pp(t, tc.src)
		if len(errs) != 0 {
			t.Errorf("%s: unexpected errors: %+v", tc.name, errs)
		}
		if got := strings.Join(texts(toks), " "); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
		for _, tk := range toks {
			if tk.layout != 0 {
				t.Errorf("%s: %q keeps its layout in the output", tc.name, tk.Text)
			}
		}
	}
}

// TestExpansionLayoutErrors holds the broken forms beside the ones
// TestExpansionLayout accepts: each is reported once, at the use or the
// directive, and what follows is still read.
func TestExpansionLayoutErrors(t *testing.T) {
	for _, tc := range []struct{ name, src, message, want string }{
		{"define of an empty actual", "`define D(N) `define N \\\ny\n`D()\nz", "define not followed by a macro name", "y z"},
		{"define of a number", "`define D(N) `define N\n`D(5)\nz", "define not followed by a macro name", "z"},
		{"define alone in a macro", "`define D(N) `define \\\nN y\n`D(FOO)\nz", "define not followed by a macro name", "FOO y z"},
		{"define of a directive", "`define D(N) `define N\n`D(ifdef)\nz", "is a compiler directive and cannot be redefined", "z"},
		{"open formal list", "`define D(N) `define N(x\n`D(FOO)\nz", "missing closing ')'", "z"},
		{"recursion through an argument", "`define F(a) a``_x\n`define G `F(`G)\n`G\nz", "macro `G expands to a use of itself", "G _x z"},
		{"recursion beside a paste", "`define R r``_`R\n`R\nz", "macro `R expands to a use of itself", "r_ R z"},
		{"recursion through a pasted use", "`define A `B``x\n`define B `A\n`A\nz", "macro `A expands to a use of itself", "A x z"},
		{"pasted use without arguments", "`define m_(x) x\n`define J(a) `m_``a\n`J(b)\nz", "referenced without arguments", "m_ b z"},
		{"open argument list", "`define P pre\n`define J(a) a``_x\n`J(`P\nz", "unterminated argument list", "J ( pre z"},
	} {
		toks, errs := pp(t, tc.src)
		if len(errs) != 1 || !strings.Contains(errs[0].Message, tc.message) || errs[0].Clause != "22.5.1" {
			t.Errorf("%s: errors %+v, want one, %q", tc.name, errs, tc.message)
		}
		if got := strings.Join(texts(toks), " "); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestJoinedTokenOrigin: a joined token stands where its first part was
// written, and leads to the macro use, also where that part is plain source,
// whose text it no longer is.
func TestJoinedTokenOrigin(t *testing.T) {
	for _, tc := range []struct {
		src             string
		text            string
		line, character int // the first part
		macro           string
		useLine, useCh  int // the use written in the source
	}{
		{"`define P pre\n`define J(a) a``_x\n\"\U0001D11E\" `J(`P)", "pre_x", 0, 10, "P", 2, 8},
		{"`define P pre\n`define J(a) /*\U0001D11E*/ x_``a\n`J(`P)", "x_pre", 1, 20, "J", 2, 0},
		{"`define M _v\n\"\U0001D11E\" foo`M", "foo_v", 1, 5, "M", 1, 8},
		{"`define I(N) /*\U0001D11E*/ \\i_``N ;\n`I(a)", `\i_a`, 0, 20, "I", 1, 0},
	} {
		toks, errs := pp(t, tc.src)
		if len(errs) != 0 {
			t.Fatalf("%q: %+v", tc.src, errs)
		}
		var got *Token
		for i := range toks {
			if toks[i].Text == tc.text {
				got = &toks[i]
			}
		}
		if got == nil || got.InvokedFrom == nil {
			t.Errorf("%q: no expanded token %q in %+v", tc.src, tc.text, toks)
			continue
		}
		if got.Line != tc.line || got.Character != tc.character || got.MacroName != tc.macro {
			t.Errorf("%q: %q of %s at %d:%d, want %s, %d:%d", tc.src, got.Text, got.MacroName, got.Line, got.Character, tc.macro, tc.line, tc.character)
		}
		if use := outermostUse(*got); use.Line != tc.useLine || use.Character != tc.useCh {
			t.Errorf("%q: used at %d:%d, want %d:%d", tc.src, use.Line, use.Character, tc.useLine, tc.useCh)
		}
	}
}

// TestSplitNamePositions: a part of an escaped identifier that joins nothing
// keeps its own place in it, in UTF-16 columns.
func TestSplitNamePositions(t *testing.T) {
	parts := splitName(Token{Token: token.Token{Kind: token.KindIdent, Text: "\\\U0001D11E_``ab``.c", Line: 3, Character: 7}})
	var got []string
	for _, p := range parts {
		got = append(got, fmt.Sprintf("%s@%d:%d", p.Text, p.Line, p.Character))
	}
	if want := "\\\U0001D11E_@3:7 ``@3:11 ab@3:13 ``@3:15 .@3:17 c@3:18"; strings.Join(got, " ") != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestDefinedDecidesPaste: whether the name beside a paste is a macro decides
// how it is read, so it is one the result depends on.
func TestDefinedDecidesPaste(t *testing.T) {
	r := PreprocessDetailed("t.sv", "`define J(a) `m_``a\n`J(b)", nil, Options{RecordReferences: true})
	if got := strings.Join(r.References, " "); got != "J m_ m_b" {
		t.Errorf("references %q", got)
	}
}

// TestJoinUndoesKeyword: "module" that a use makes part of a longer name opened
// no design element, so `resetall after it is legal (LRM 22.3).
func TestJoinUndoesKeyword(t *testing.T) {
	_, errs := pp(t, "`define X _x\nint module`X;\n`resetall\n")
	if len(errs) != 0 {
		t.Errorf("unexpected errors: %+v", errs)
	}
	_, errs = pp(t, "`define M mod\n`define U(a) a``ule\n`U(`M) m;\n`resetall\nendmodule")
	if len(errs) != 1 || errs[0].Clause != "22.3" {
		t.Errorf("errors %+v, want `resetall in a module", errs)
	}
}

// TestJoinChainCharged: each join copies the name so far, so a chain of them is
// charged for the text, and stops at the budget.
func TestJoinChainCharged(t *testing.T) {
	src := "`define A aaaaaaaaaaaaaaaa\nx" + strings.Repeat("`A", 4000)
	p := budgetRun(src, 1_000_000)
	if len(p.errs) != 1 || len(budgetErrors(p)) != 1 {
		t.Errorf("%d steps, errors %+v; want the budget spent", p.steps, p.errs)
	}
	if p = budgetRun(src, maxPreprocessSteps); len(p.errs) != 0 || len(p.output()) != 1 {
		t.Errorf("errors %+v, %d tokens; want one name", p.errs, len(p.output()))
	}
}
