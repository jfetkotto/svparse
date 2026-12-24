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

	// Across a paste, whatever the texts make one token of joins.
	{"operator from a use", "`define EQ =\n`define J(a, b) a``b\nx `J(<, `EQ) y `J(<<, `EQ) z", "x <= y <<= z"},
	{"operator through two uses", "`define EQ =\n`define E2 `EQ\n`define J(a, b) a``b\n`define K(a) `J(a, `E2)\n`K(<) z", "<= z"},
	{"system name", "`define D display\n`define J(x) $``x\n`J(`D) `J(display)", "$display $display"},
	{"operator after a use with arguments", "`define P(x) x\n`define J(a) a``=\n`J(`P(<))", "<="},
	{"digits of a base", "`define N 5\n`define J(b) 8'h``b\n`J(`N)", "8'h5"},
	{"empty use before a paste", "`define E\n`define J(a) <``a``=\n`J(`E)", "<="},
	{"operators that make no token", "`define S *\n`define J(a) +``a``;\n`J(`S)", "+ * ;"},
	{"operator without a paste", "`define EQ =\n`define J(a) <a\n`J(`EQ) <`EQ", "< = < ="},

	// A formal after a backtick is the name of the macro used.
	{"use of a formal", "`define P 4\n`define L(x) `x\n`L(P)", "4"},
	{"use of a formal with arguments", "`define P(z) z+1\n`define L(x) `x(3) `x (4)\n`L(P)", "3 + 1 4 + 1"},
	{"more than the name", "`define P(z) z\n`define L(x) `x\n`L(P(7) + P)", "7 + P"},
	{"formal before a macro of its name", "`define x 9\n`define P 4\n`define L(x) `x\n`L(P) `x", "4 9"},
	{"default as the name", "`define P 4\n`define L(x = P) `x\n`L()", "4"},
	{"use of a formal pasted", "`define P_q 4\n`define L(x) `x``_q\n`L(P)", "4"},
	{"use of a formal, then pasted", "`define P a\n`define L(x) `x``_q\n`L(P)", "a_q"},
	{"directive from a formal", "`define L(x) `x A 1\n`L(define)\n`A", "1"},
	{"formal named as a directive", "`define L(define) `define A 1\n`L(P)\n`A", "1"},
	{"undefined name of a formal", "`define L(x) `x y\n`L(P)", "P y"},
	{"through a nested define", "`define P 4\n`define L(x) `define I `x\n`L(P)\n`I", "4"},
	{"in a string", "`define L(x) `\"a `x`\"\n`L(3)", `"a 3"`},

	// The lines of a `""" string are the macro text's (LRM 22.5.1).
	{"lines of a triple-quoted string", "`define T(a) `\"\"\"l1\\\nl2 a\\\nl3`\"\"\"\n\n`T(FOO)", "\"\"\"l1\nl2 FOO\nl3\"\"\""},
	{"new lines at its ends", "`define T(a) `\"\"\"\\\na\\\n`\"\"\"\n\n`T(FOO)", "\"\"\"\nFOO\n\"\"\""},
	{"new line of an actual in one", "`define T(a) `\"\"\"a b`\"\"\"\n`T(x\ny)", "\"\"\"x\ny b\"\"\""},

	// Without a paste.
	{"text against a use", "`define M1 _v\n`define M2(ARG) foo`M1``ARG\n`M2(2)", "foo_v2"},
	{"text after a use", "`define F(a) a\n`define D foo`F(_z)_k foo `F(_z) _k\n`D", "foo_z_k foo _z _k"},
	{"two uses", "`define F foo\n`define D `F`F `F `F\n`D", "foofoo foo foo"},
	{"a keyword", "`define M mod\n`define J(a) a``ule\n`J(`M)", "module"},
	{"a time literal", "`define NS ns\n`define D 10`NS\n`D", "10ns"},
	{"nothing to join", "`define M -1\n`define N 4\na`M `N'h3 `N`M", "a - 1 4 'h3 4 - 1"},
	{"a directive between", "`define A a\n`A`undef B\nb", "a b"},

	{"actual of several tokens", "`define J(a) size``a v_``a``_x\n`J(4K)", "size4K v_4K_x"},

	// A formal replaced by nothing leaves its white space.
	{"white space before a run of pastes", "`define J(a) `\"x ````a`\"\n`J(b)", `"x b"`},
	{"empty actual before white space", "`define J(a) x``a y z a``w\n`J()", "x y z w"},

	{"empty first and last formal", "`define J(a, b) a b\nx`J(, y) `J(y,)z x`J(,)z", "x y y z x z"},

	// A new line that starts or ends macro text is part of it.
	{"new line first", "`define F \\\n _v\n`define D foo`F foo```F\n`D", "foo _v foo _v"},
	{"new line first, with formals", "`define F(x) \\\n x\n`define D foo`F(_v)\n`D", "foo _v"},
	{"new line last", "`define F foo \\\n\n`define D `F``_v `F()_v\n`D", "foo _v foo ( ) _v"},
	{"new line after a comment", "`define F foo // c \\\n\n`define D(a) a``_v\n`D(`F)", "foo _v"},
	{"new line only", "`define F \\\n\n`define D foo`F``_v\n`D", "foo _v"},
	{"new line within", "`define G \\\n b \\\n\n`define F `G\n`define D(x) a``x``c\n`D(`F)", "a b c"},
	{"new line that is not at an end", "`define F _v \\\n w\n`define D foo`F``x\n`D", "foo_v wx"},
	{"new line before a paste", "`define F \\\n ``_v``w``\\\n\n`define D foo`F``x\n`D", "foo _vw x"},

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
	// A macro use in one is expanded there, up to the white space that ends it.
	{"use in an escaped name", "`define P pre\n`define I(N) \\q_``N z\n`I(`P)", `\q_pre z`},
	{"more of the name after a use", "`define P pre\n`define I(N) \\q_``N``_y[0] z\n`I(`P)", `\q_pre_y[0] z`},
	{"two uses in one", "`define P a\n`define Q b\n`define I(N, O) \\q_``N``O``N z\n`I(`P, `Q)", `\q_aba z`},
	{"use with arguments in one", "`define P(a, b) a.b\n`define I(N) \\q_``N``_y z\n`I(`P(c, `P(d, e)))", `\q_c.d.e_y z`},
	{"nested use in one", "`define P pre\n`define Q `P\n`define I(N) \\q_``N z\n`I(`Q)", `\q_pre z`},
	{"empty use in one", "`define E\n`define I(N) \\q_``N``_y z\n`I(`E)", `\q__y z`},
	{"name of a use alone", "`define P pre\n`define I(N) \\``N z\n`I(`P)", `\pre z`},
	{"white space from a use", "`define P a b\n`define I(N) \\q_``N``_y z\n`I(`P)", `\q_a b_y z`},
	{"new line from a use", "`define P a \\\n\n`define I(N) \\q_``N``_y z\n`I(`P)", `\q_a _y z`},
	{"use and more in the actual", "`define P pre\n`define I(N) \\q_``N z\n`I(a`P.b[0])", `\q_apre.b[0] z`},
	{"text after a use without arguments", "`define P pre\n`define I(N) \\q_``N z\n`I(`P(3))", `\q_pre(3) z`},
	{"escaped name from a use", "`define P \\e \n`define I(N) \\q_``N z\n`I(`P)", `\q_\e z`},
	{"undefined macro in one", "`define I(N) \\q_``N``_y z\n`I(`NOPE)", "\\q_`NOPE_y z"},
	{"line in one", "`define I(N) \\q_``N z\n`I(`__LINE__)", `\q_2 z`},
	{"default in one", "`define P pre\n`define I(N=`P) \\q_``N z\n`I()", `\q_pre z`},
	{"one as an actual", "`define P pre\n`define W(x) x[0] x``_z\n`define I(N) `W(\\q_``N )\n`I(`P)", `\q_pre [ 0 ] \q_pre _z`},
	{"one in an argument of a use", "`define P pre\n`define G(a) k a.b\n`define I(N) \\q_``N z\n`I(`G(c.`P))", `\q_k c . pre . b z`},
	{"one in a nested define", "`define P pre\n`define I(N) `define K \\q_``N z\n`I(`P)\n`K", `\q_pre z`},
	{"one after its use is redefined", "`define P pre\n`define I(N) `define P new \\\n \\q_``N z\n`I(`P)", `\q_new z`},
	{"bracket that could end a list", "`define P pre\n`define I(N) \\q_``N(3) z\n`I(`P)", "\\q_``N(3) z"},
	{"use written in one", "`define P pre\n`define I(N) \\q_`P``N z\n`I(a)", "\\q_`Pa z"},
	{"use after a paste in one", "`define P pre\n`define I(N) \\q_```P``N z\n`I(a)", "\\q_```P``N z"},
	// Decided: one name with no paste is one identifier (LRM 5.6.1), and what
	// "\N " stands for with an actual of several tokens the LRM does not say.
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
		{"use of a number", "`define L(x) `x;\n`L(3)\nz", "\"x\" is used as a macro name", "3 ; z"},
		{"use of nothing", "`define L(x) `x;\n`L()\nz", "\"x\" is used as a macro name", "; z"},
		{"use of a use", "`define P Q\n`define L(x) `x;\n`L(`P)\nz", "\"x\" is used as a macro name", "Q ; z"},
		{"use of no argument", "`define L(x, y) `y;\n`L(3)\nz", "without required argument", "; z"},
		{"formal naming its own macro", "`define L(x) `x(x)\n`L(L)\nz", "macro `L expands to a use of itself", "L ( L ) z"},
		{"open argument list of a formal", "`define P(a) a\n`define L(x) `x(1\n`L(P)\nz", "unterminated argument list", "P ( 1 z"},
		{"recursion in an escaped name", "`define I(N) \\q_``N \n`define R `I(`R)\n`R\nz", "macro `R expands to a use of itself", "\\q_`R z"},
		{"open argument list in an escaped name", "`define P(a) a\n`define I(N) \\q_``N \n`I(`P)\nz", "referenced without arguments", "\\q_`P z"},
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
		errors          int
	}{
		{"`define P pre\n`define J(a) a``_x\n\"\U0001D11E\" `J(`P)", "pre_x", 0, 10, "P", 2, 8, 0},
		{"`define P pre\n`define J(a) /*\U0001D11E*/ x_``a\n`J(`P)", "x_pre", 1, 20, "J", 2, 0, 0},
		{"`define M _v\n\"\U0001D11E\" foo`M", "foo_v", 1, 5, "M", 1, 8, 1},
		{"`define EQ =\n`define J(a) /*\U0001D11E*/ <``a\nx `J(`EQ)", "<=", 1, 20, "J", 2, 2, 0},
		{"`define P 4\n`define L(x) /*\U0001D11E*/ `x\n`L(P)", "4", 0, 10, "P", 2, 0, 0},
		{"`define L(x) /*\U0001D11E*/ `x\n`L(P)", "P", 0, 20, "L", 1, 0, 0},
		{"`define P a\n`define I(N) /*\U0001D11E*/ \\i_``N``_z ;\n`I(`P)", `\i_a_z`, 1, 20, "I", 2, 0, 0},
		{"`define I(N) /*\U0001D11E*/ \\i_``N ;\n`I(a)", `\i_a`, 0, 20, "I", 1, 0, 0},
	} {
		toks, errs := pp(t, tc.src)
		if len(errs) != tc.errors {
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
		if !got.Joined && tc.text != "4" {
			t.Errorf("%q: %q is not marked as joined", tc.src, got.Text)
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
	_, errs := pp(t, "`define X _x\n`define D int module`X;\n`D\n`resetall\n")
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
	src := "`define A aaaaaaaaaaaaaaaa\n`define D x" + strings.Repeat("`A", 4000) + "\n`D"
	p := budgetRun(src, 1_000_000)
	if len(p.errs) != 1 || len(budgetErrors(p)) != 1 {
		t.Errorf("%d steps, errors %+v; want the budget spent", p.steps, p.errs)
	}
	if p = budgetRun(src, maxPreprocessSteps); len(p.errs) != 0 || len(p.output()) != 1 {
		t.Errorf("errors %+v, %d tokens; want one name", p.errs, len(p.output()))
	}
}

// TestSplitEscapedCharged: splitting an escaped identifier at its pastes is
// charged for each part, also when the last one holds a macro use and the name is
// left whole for the bracket beside it, and the actuals are looked through once,
// not once a part.
func TestSplitEscapedCharged(t *testing.T) {
	const parts = 5000
	src := "`define P p\n`define F(B, A=" + strings.Repeat("a.", parts) + "a) \\x" + strings.Repeat("``A", parts) + "``B``( ;\n"
	base := budgetRun(src, maxPreprocessSteps).steps
	one := budgetRun(src+"`F(`P)\n", maxPreprocessSteps)
	if len(one.errs) != 0 || len(one.output()) != 2 {
		t.Fatalf("errors %+v, %d tokens", one.errs, len(one.output()))
	}
	if n := one.steps - base; n < 2*parts || n > 3*parts {
		t.Errorf("a use took %d steps, want about two for each of %d parts", n, parts)
	}
	p := budgetRun(src+strings.Repeat("`F(`P)\n", 1000), 200_000)
	if len(p.errs) != 1 || len(budgetErrors(p)) != 1 || p.steps > 200_000+3*parts {
		t.Errorf("%d steps, errors %+v; want the budget spent", p.steps, p.errs)
	}
}

// TestNameOfUsesCharged: each use joined to an escaped identifier copies the
// name so far, which is charged.
func TestNameOfUsesCharged(t *testing.T) {
	src := "`define P aaaaaaaaaaaaaaaa\n`define F(A) \\x" + strings.Repeat("``A", 4000) + " ;\n`F(`P)\n"
	if p := budgetRun(src, 1_000_000); len(p.errs) != 1 || len(budgetErrors(p)) != 1 {
		t.Errorf("%d steps, errors %+v; want the budget spent", p.steps, p.errs)
	}
	if p := budgetRun(src, maxPreprocessSteps); len(p.errs) != 0 || len(p.output()) != 2 {
		t.Errorf("errors %+v, %d tokens; want one name", p.errs, len(p.output()))
	}
}

// TestSplitAtUse: a name or number whose parts meet at the edge of a macro use
// written in the source itself is one token, reported once (LRM 22.5.1).
func TestSplitAtUse(t *testing.T) {
	const defs = "`define M _v\n`define F foo\n`define ID(x) x\n`define E\n`define N 5\n`define EN `E`N\n`define ELSE else\n`define END end\n`define W 32\n`define G(x) x``_g\n"
	const line = 10
	for _, tc := range []struct {
		src, want string
		token     string // the token reported, if any
		character int
	}{
		{"foo`M;", "foo_v ;", "foo_v", 3},
		{"\"\U0001D11E\" foo`M;", "\"\U0001D11E\" foo_v ;", "foo_v", 8},
		{"`F`M", "foo_v", "foo_v", 2},
		{"`ID(foo)_k", "foo_k", "foo_k", 8},
		{"1`N", "15", "15", 1},
		{"init`ID(ial) x;", "initial x ;", "initial", 4},
		{"foo`M`M`ID(_a)_b `F", "foo_v_v_a_b foo", "foo_v_v_a_b", 3},
		{"foo`E`N", "foo5", "foo5", 5},
		{"foo`EN", "foo5", "foo5", 3},
		{"foo`E()_v", "foo ( ) _v", "", 0},
		{"foo`ID()_v", "foo_v", "foo_v", 8},
		{"foo`__LINE__", "foo11", "foo11", 3},
		{"foo`G(`F)", "foofoo_g", "foofoo_g", 3},
		{"10`ID(ns)", "10ns", "10ns", 2},
		{"else`M `ELSE`M `ELSE`END `ID(end)x", "else _v else _v else end end x", "", 0},
		{"32'd`N 'sh`N `W'd5 4'b0 `N", "32'd5 'sh5 32 'd5 4'b0 5", "", 0},
		{"foo `M (`N) `F /**/`M `ID(a`M) `G(`F)", "foo _v ( 5 ) foo _v a_v foo_g", "", 0},
		{"`begin_keywords \"1364-1995\"\nlogic`M\n`end_keywords", "logic_v", "logic_v", 5},
	} {
		toks, errs := pp(t, defs+tc.src)
		if got := strings.Join(texts(toks), " "); got != tc.want {
			t.Errorf("%q: got %q, want %q", tc.src, got, tc.want)
		}
		if tc.token == "" {
			if len(errs) != 0 {
				t.Errorf("%q: errors %+v", tc.src, errs)
			}
			continue
		}
		want := line + strings.Count(tc.src[:strings.Index(tc.src, "`M")+1], "\n")
		if len(errs) != 1 || errs[0].Message != fmt.Sprintf("token %q is split across the edge of a macro use", tc.token) ||
			errs[0].Clause != "22.5.1" || errs[0].Line != want || errs[0].Character != tc.character {
			t.Errorf("%q: errors %+v, want %q split at %d:%d", tc.src, errs, tc.token, want, tc.character)
		}
	}
}

// TestFormalsWithUse: the first of two formals of one name counts, and a
// default only where it is used.
func TestFormalsWithUse(t *testing.T) {
	use := []Token{{Token: token.Token{Kind: token.KindDirective, Text: "P"}}}
	name := []Token{{Token: token.Token{Kind: token.KindIdent, Text: "p"}}}
	def := &macroDef{params: []macroParam{
		{name: "a"}, {name: "a"}, {name: "b", hasDefault: true, defaultToks: use},
		{name: "c", hasDefault: true, defaultToks: use}, {name: "d", hasDefault: true, defaultToks: use},
	}}
	got := formalsWithUse(def, [][]Token{name, use, name, nil})
	if got["a"] || got["b"] || !got["c"] || !got["d"] {
		t.Errorf("got %v, want c and d", got)
	}
}
