package sema

import (
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

// baseCycleSources are programs whose base classes or interface classes lead
// back to themselves through typedefs, scoped names and nested classes, or
// branch into one another, each of which once overflowed the stack or ran
// for longer than anyone would wait.
var baseCycleSources = []string{
	// A extends its own nested class B through the typedef T; finding the
	// base of B looks through the members A inherits, and so the base of A.
	"package p;typedef A T class A extends T::B class B extends a",
	"package p typedef A::B T class A extends T ... class B extends C",
	"package p; typedef class A; typedef A T; class A extends T::B; class B extends X; endclass endclass endpackage module m; p::A h; initial h.y = 1; endmodule",
	"package p; typedef class A; typedef A::B T; class A extends T; class B extends C; endclass endclass endpackage module m; p::A h; initial h = new; endmodule",
	"class A extends A::B; class B extends x; endclass endclass module m; A a; initial a.x = 1; endmodule",
	"package p; typedef p::A T; class A extends T::B; class B extends T::C; class C extends y; endclass endclass endclass endpackage module m; p::A a; initial a.y = 1; endmodule",
	"typedef class A; typedef A::B::C T; class A extends T; class B extends T; class C extends T; int z; endclass endclass endclass module m; A a; initial a.z = 1; endmodule",
	"class A extends B::T; typedef int T; endclass class B extends A; endclass module m; B b; endmodule",
	// A cycle of bases, which gives the class types no base so that a walk
	// up Class.Super, as the conditional operator's does, ends.
	"typedef class B; class A extends B; int x; endclass class B extends A; endclass class C; endclass module m; A a; B b; C c; C r; initial begin r = 1 ? a : c; r = 1 ? c : a; a = b; b = a; a.x = 1; end endmodule",
	"class A extends B; typedef A T; endclass class B extends A::T; endclass module m; A a; B b; initial a = 1 ? a : b; endmodule",
	"class C1 extends C2; endclass class C2 extends C3; endclass class C3 extends C1; int v; endclass class D extends C1; endclass module m; C1 c; D d; initial begin c.v = 1; c = 1 ? d : c; end endmodule",
	// Interface classes that extend each other, and a lattice whose every
	// level extends both classes of the level below.
	"typedef interface class B; interface class A extends B, B; endclass interface class B extends A, A; endclass class C implements A, B; endclass module m; C c; endmodule",
	"interface class A extends B, C; endclass interface class B extends C, A; endclass interface class C extends A, B; pure virtual function void f(); typedef int T; endclass class D implements A, B, C; endclass module m; D d; endmodule",
	lattice(40),
}

// lattice is n levels of interface classes, each extending both of the level
// below, all reaching one interface class by 2^n paths, implemented by a
// class (LRM 8.26.6.3 allows the diamond).
func lattice(n int) string {
	var b strings.Builder
	b.WriteString("interface class P0; pure virtual function void f(); typedef int T; endclass interface class Q0 extends P0; endclass ")
	for k := 1; k <= n; k++ {
		for _, x := range []string{"P", "Q"} {
			b.WriteString("interface class " + x + itoa(k) + " extends P" + itoa(k-1) + ", Q" + itoa(k-1) + "; endclass ")
		}
	}
	b.WriteString("class C implements P" + itoa(n) + ", Q" + itoa(n) + "; virtual function void f(); endfunction endclass module m; C c; initial c.f(); endmodule")
	return b.String()
}

func itoa(i int) string {
	if i < 10 {
		return string(rune('0' + i))
	}
	return itoa(i/10) + string(rune('0'+i%10))
}

// TestBaseCyclesEnd asks every question a language server asks of each
// source, and fails if one does not finish in time: every walk over base
// classes, typedefs and interface classes is bounded.
func TestBaseCyclesEnd(t *testing.T) {
	for _, src := range baseCycleSources {
		done := make(chan struct{})
		go func() {
			defer close(done)
			askEverything(t, src)
		}()
		select {
		case <-done:
		case <-time.After(30 * time.Second):
			t.Fatalf("did not finish: %q", src)
		}
	}
}

// askEverything runs the checks over src and asks for the type of every
// symbol, every name and every expression in every scope.
func askEverything(t *testing.T, src string) {
	toks, _ := preprocessor.Preprocess("t.sv", src, nil)
	file, _ := parser.Parse("t.sv", toks) // some are cut short, as when typed
	c := NewCompilation(Options{})
	c.AddFile(file)
	m := c.Model()
	m.CheckStatements()
	m.CheckNames()
	in := m.NewInstance(nil)
	var scopes []*Scope
	ast.Walk(each(func(n ast.Node) {
		if s, ok := m.ScopeOf(n); ok {
			scopes = append(scopes, s)
		}
	}), file)
	for _, s := range scopes {
		for _, sym := range s.Symbols() {
			if ty, _ := m.TypeOf(sym); ty != nil {
				if cl, ok := Resolve(ty).(*Class); ok {
					superChainEnds(t, cl)
				}
			}
			s.Lookup(sym.Name)
		}
		ast.Walk(each(func(n ast.Node) {
			if sel, ok := n.(*ast.MemberSelect); ok {
				m.MemberSymbol(s, sel)
			}
			if e, ok := n.(ast.Expr); ok {
				m.Query(s, e)
				in.Query(s, e)
			}
		}), s.Node)
	}
}

// superChainEnds fails if following Class.Super from cl comes back to a
// class it has passed.
func superChainEnds(t *testing.T, cl *Class) {
	seen := map[*Class]bool{}
	for c := cl; c != nil; c = c.Super {
		if seen[c] {
			t.Errorf("class %s: Super leads back to %s", cl.Name, c.Name)
			return
		}
		seen[c] = true
	}
}

// TestBaseThroughTypedefs checks that a base class named through typedefs,
// scoped names and nested classes is found, with the members it gives, and
// that no class-rule error is reported for it (LRM 8.13, 8.23, 6.18).
func TestBaseThroughTypedefs(t *testing.T) {
	for _, src := range []string{
		// A class nested in another, named through a typedef of the outer one.
		"module m; class O; class I; int v; endclass endclass typedef O T; typedef O::I TI; class D1 extends T::I; function void f(); v = 1; endfunction endclass class D2 extends TI; function void f(); v = 2; endfunction endclass D1 a; D2 b; initial begin a = new; b = new; a.f(); b.f(); a.v = b.v; end endmodule",
		// A package typedef of the base, named again in a class.
		"package p; class Base; int v; endclass typedef Base T; endpackage class Outer; typedef p::T T2; class Inner extends T2; function void f(); v = 1; endfunction endclass endclass module m; Outer::Inner h; initial begin h = new; h.f(); h.v = 2; end endmodule",
		// A class whose base is its own nested class, through a typedef of
		// itself: no cycle of bases, as slang agrees.
		"package p; typedef class A; typedef A T; class A extends T::B; class B extends Base; endclass endclass class Base; int v; endclass endpackage module m; p::A h; initial begin h = new; h.v = 1; end endmodule",
		// A forward typedef completed by the class it names.
		"typedef class B; typedef B TB; class A extends TB; function void f(); w = 1; endfunction endclass class B; int w; endclass module m; A a; initial begin a = new; a.w = 1; end endmodule",
	} {
		if got := codes(checkSrc(t, src)) + codes(checkNames(t, src)); got != "" {
			t.Errorf("%s: got %q", src, got)
		}
	}
}

// modelOf builds the model of the files given as path and source pairs, in
// that order, ignoring parse errors.
func modelOf(files ...[2]string) (*Compilation, *Model) {
	c := NewCompilation(Options{})
	for _, f := range files {
		toks, _ := preprocessor.Preprocess(f[0], f[1], nil)
		file, _ := parser.Parse(f[0], toks)
		c.AddFile(file)
	}
	return c, c.Model()
}

// baseTable is the base the model found for each class, by the classes'
// hierarchical names, and which of them it found on a cycle.
func baseTable(m *Model) map[string]string {
	out := map[string]string{}
	for cs, sym := range m.bases {
		v := ""
		if sym != nil {
			v = sym.Child.Path()
		}
		if m.cyclic[cs] {
			v += " (cycle)"
		}
		if m.openBase[cs] {
			v += " (open)"
		}
		out[cs.Path()] = v
	}
	return out
}

// reportedIn is what the checks report, as text without positions when
// lines is false.
func reportedIn(m *Model, lines bool) []string {
	var out []string
	for _, ds := range [][]diag.Diagnostic{m.CheckStatements(), m.CheckNames()} {
		for _, d := range ds {
			s := d.Code + " " + d.Message
			if lines {
				s = d.Range.File + ":" + itoa(d.Range.Line) + " " + s
			}
			out = append(out, s)
		}
	}
	slices.Sort(out)
	return out
}

// chainPackage is package p: C0 declares m0 and a nested class Inner, and
// each Ck of C1 to Cn extends C(k-1), through a typedef when hops is set.
func chainPackage(n int, hops bool) []string {
	lines := []string{"class C0; int m0; class Inner; int iv; endclass endclass"}
	for k := 1; k <= n; k++ {
		if hops && k%2 == 0 {
			lines = append(lines, "typedef C"+itoa(k-1)+" T"+itoa(k-1)+"; class C"+itoa(k)+" extends T"+itoa(k-1)+"; endclass")
		} else {
			lines = append(lines, "class C"+itoa(k)+" extends p::C"+itoa(k-1)+"; endclass")
		}
	}
	return lines
}

// TestBaseTableOrderIndependent checks that the base of each class, which
// classes are on a cycle and what the checks report do not depend on the
// order of the files or of the declarations in a package: a chain longer
// than any depth limit, with typedef hops, named from another file, and
// cycles through typedefs and nested classes.
func TestBaseTableOrderIndependent(t *testing.T) {
	decls := append(chainPackage(70, true),
		"typedef class A; typedef A TA; class A extends TA::B; class B extends Base; int bv; endclass endclass",
		"class Base; int v; endclass",
		"typedef class Y; typedef Y TY; class X extends TY; int x; endclass",
		"class Y extends X; endclass",
		"class N extends N::M; class M extends q; endclass endclass",
	)
	top := "class D extends p::C70::Inner; function void g(); iv = 1; endfunction endclass\n" +
		"module m; p::C7 c7; p::C69 c69; p::A a; p::X x; D d; int i; initial begin c7 = new; d = new; i = c7.zzz; i = c7.m0 + c69.m0 + a.v + a.bv + x.x + x.nope; end endmodule\n"
	pkg := func(ds []string) string { return "package p;\n" + strings.Join(ds, "\n") + "\nendpackage\n" }

	_, m := modelOf([2]string{"top.sv", top}, [2]string{"pkg.sv", pkg(decls)})
	table, reported := baseTable(m), reportedIn(m, true)
	if got := table["p.C70"]; got != "p.C69 (open)" {
		t.Errorf("C70 extends %q", got)
	}
	if got := table["p.C7"]; got != "p.C6" {
		t.Errorf("C7 extends %q", got)
	}
	if !slices.ContainsFunc(reported, func(s string) bool { return strings.Contains(s, `"zzz"`) }) {
		t.Errorf("c7.zzz not reported: %q", reported)
	}
	_, m = modelOf([2]string{"pkg.sv", pkg(decls)}, [2]string{"top.sv", top})
	if got := baseTable(m); !maps.Equal(got, table) {
		t.Errorf("file order changes the table:\n%v\n%v", got, table)
	}
	if got := reportedIn(m, true); !slices.Equal(got, reported) {
		t.Errorf("file order changes what is reported:\n%q\n%q", got, reported)
	}

	unordered := reportedIn(m, false)
	rng := rand.New(rand.NewPCG(1, 2))
	for range 20 {
		shuffled := slices.Clone(decls)
		rng.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
		files := [][2]string{{"pkg.sv", pkg(shuffled)}, {"top.sv", top}}
		if rng.IntN(2) == 0 {
			files[0], files[1] = files[1], files[0]
		}
		_, m := modelOf(files...)
		if got := baseTable(m); !maps.Equal(got, table) {
			t.Fatalf("declaration order changes the table:\n%v\n%v", got, table)
		}
		if got := reportedIn(m, false); !slices.Equal(got, unordered) {
			t.Fatalf("declaration order changes what is reported:\n%q\n%q", got, unordered)
		}
	}
}

// TestLongClassChains resolves chains of 200 and 10,000 classes, declared
// base first and base last, with and without typedef hops: every base is
// found and a member of the first class is found from the last. The chain is
// longer than baseChainLimit, so it counts as open and an undeclared member
// is not reported (see hasOpenBase).
func TestLongClassChains(t *testing.T) {
	for _, n := range []int{200, 10000} {
		for _, hops := range []bool{false, true} {
			for _, reversed := range []bool{false, true} {
				lines := chainPackage(n, hops)
				if reversed {
					slices.Reverse(lines)
				}
				last := "C" + itoa(n)
				src := "package p;\n" + strings.Join(lines, "\n") + "\nendpackage\n" +
					"module m; p::" + last + " c; int i; initial begin c = new; i = c.m0 + c.zzz; end endmodule\n"
				_, m := modelOf([2]string{"chain.sv", src})
				pkg, _ := m.comp.Package("p")
				ps, _ := m.DefinitionScope(pkg)
				sym, _ := ps.Own(last)
				depth := 0
				for sc := m.superScope(sym.Child); sc != nil; sc = m.superScope(sc) {
					depth++
				}
				if depth != n {
					t.Errorf("n=%d hops=%v reversed=%v: chain of %d bases", n, hops, reversed, depth)
				}
				if !sym.Child.Lookup("m0").Found() {
					t.Errorf("n=%d hops=%v reversed=%v: m0 not inherited", n, hops, reversed)
				}
				if !m.hasOpenBase(sym.Child) {
					t.Errorf("n=%d hops=%v reversed=%v: not open", n, hops, reversed)
				}
				if got := reportedIn(m, false); len(got) != 0 {
					t.Errorf("n=%d hops=%v reversed=%v: reported %q", n, hops, reversed, got)
				}
			}
		}
	}
}

// TestDeepInterfaceChain checks that a method of an interface class 45
// levels up a chain of interface classes that extend one another is
// required of the class implementing the last (LRM 8.26.2): the walk that
// gathers them has no depth limit.
func TestDeepInterfaceChain(t *testing.T) {
	var b strings.Builder
	b.WriteString("interface class I0; pure virtual function void f(); endclass ")
	for k := 1; k <= 45; k++ {
		b.WriteString("interface class I" + itoa(k) + " extends I" + itoa(k-1) + "; endclass ")
	}
	b.WriteString("class C implements I45; endclass module m; C c; endmodule")
	if got := codes(checkSrc(t, b.String())); got != "class-rule" {
		t.Errorf("got %q", got)
	}
}

// TestNestedBaseResolution resolves 10,000 classes declared last first, each
// extending "C(k-1)::Self", a typedef only C0 declares: finding the base of
// each needs the base of the one before, so the resolutions nest as deep as
// the chain, which must not exhaust the stack or change what is found.
func TestNestedBaseResolution(t *testing.T) {
	const n = 10000
	lines := []string{"class C0; int m0; typedef C0 Self; endclass"}
	for k := 1; k <= n; k++ {
		lines = append(lines, "class C"+itoa(k)+" extends C"+itoa(k-1)+"::Self; endclass")
	}
	slices.Reverse(lines)
	src := "package p;\n" + strings.Join(lines, "\n") + "\nendpackage\nmodule m; p::C" + itoa(n) + " c; int i; initial i = c.m0 + c.zzz; endmodule\n"
	_, m := modelOf([2]string{"c.sv", src})
	for cs, sym := range m.bases {
		if cs.Name != "C0" && (sym == nil || sym.Name != "C0") {
			t.Fatalf("%s extends %v", cs.Name, sym)
		}
	}
	if got := reportedIn(m, false); len(got) != 1 || !strings.Contains(got[0], `"zzz"`) {
		t.Errorf("reported %q", got)
	}
}

// chainOf is n classes C0 to C(n-1) in a module, each extending the one
// before; first is the body of C0 and last that of C(n-1). The module is
// left open.
func chainOf(n int, first, last string) string {
	var b strings.Builder
	b.WriteString("module m; class C0; " + first + " endclass ")
	for k := 1; k < n; k++ {
		body := ""
		if k == n-1 {
			body = last
		}
		b.WriteString("class C" + itoa(k) + " extends C" + itoa(k-1) + "; " + body + " endclass ")
	}
	return b.String()
}

// TestLongChainsAreOpen checks that a class with 64 bases or more is taken
// as having an open base, as the checks that walk the chain stop after
// baseChainLimit classes: what is inherited from further up is not
// reported missing. A chain of 64 classes is checked in full.
func TestLongChainsAreOpen(t *testing.T) {
	for _, n := range []int{64, 65, 67} {
		last := "C" + itoa(n-1)
		for _, c := range []struct{ name, src string }{
			// LRM 8.26.2: the method is implemented by the first class.
			{"interface implemented up the chain", "interface class I; pure virtual function void f(); endclass " +
				chainOf(n-1, "virtual function void f(); endfunction", "") +
				"class D extends C" + itoa(n-2) + " implements I; endclass D d; endmodule"},
			// LRM 8.18: a protected member of the first class.
			{"inherited protected member", chainOf(n, "protected int p;", "function void g(); p = 1; endfunction") + last + " h; endmodule"},
			// LRM 18.7: a rand variable of the first class in an inline constraint.
			{"randomize with an inherited rand variable", chainOf(n, "rand int r;", "") +
				last + " h; int ok; initial ok = h.randomize() with { r > 0; }; endmodule"},
		} {
			if got := codes(checkSrc(t, c.src)) + codes(checkNames(t, c.src)); got != "" {
				t.Errorf("%d classes, %s: got %q", n, c.name, got)
			}
		}
		// A member nothing declares is reported only while the chain is
		// followed to its end.
		src := chainOf(n, "int m0;", "") + last + " h; int i; initial i = h.m0 + h.zzz; endmodule"
		want := ""
		if n <= baseChainLimit {
			want = "undeclared-identifier"
		}
		if got := codes(checkNames(t, src)); got != want {
			t.Errorf("%d classes, undeclared member: got %q, want %q", n, got, want)
		}
	}
}

// TestCycleReportsOnlyTheCycle checks that classes on a cycle of bases count
// as having an open base, so that an undeclared name or member in them is
// not reported besides the cycle itself (LRM 8.13), nor a method of an
// interface class they implement (8.26.2).
func TestCycleReportsOnlyTheCycle(t *testing.T) {
	src := "module m; interface class I; pure virtual function void f(); endclass typedef class B; " +
		"class A extends B implements I; function void g(); nope = 1; endfunction endclass class B extends A; endclass " +
		"A a; int i; initial i = a.missing; endmodule"
	if got := codes(checkSrc(t, src)) + "," + codes(checkNames(t, src)); got != "class-rule,class-rule," {
		t.Errorf("got %q", got)
	}
}

// tangle is n classes C0 to C(n-1) nested in a class W that extends the last
// of them, each Ck extending "T(k-1)::Q" where T(k-1) is a typedef of
// W::C(k-1): finding the base of each needs the members W inherits, so the
// base of W, so the bases of the classes nested in it. Its parts are given
// as lists for the caller to put in any order.
func tangle(n int) (top, typedefs, nested []string) {
	top = []string{"class S; class Q extends R; endclass endclass", "class R extends S; endclass", "typedef class W;"}
	nested = []string{"class C0 extends R; endclass"}
	for k := range n {
		typedefs = append(typedefs, "typedef W::C"+itoa(k)+" T"+itoa(k)+";")
		if k > 0 {
			nested = append(nested, "class C"+itoa(k)+" extends T"+itoa(k-1)+"::Q; endclass")
		}
	}
	return top, typedefs, nested
}

// TestTangledBasesAreLinear counts the extends clauses findBases resolves for
// tangles of 10 to 34 classes, in several declaration orders: one for each
// class, where resolving a class again for every way it is reached took
// exponential time. The bases found, and what the checks report, are the
// same in every order.
func TestTangledBasesAreLinear(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	for n := 10; n <= 34; n += 4 {
		top, typedefs, nested := tangle(n)
		var table map[string]string
		var reported []string
		for order := range 6 {
			if order > 0 {
				for _, l := range [][]string{top[:2], typedefs, nested} {
					rng.Shuffle(len(l), func(i, j int) { l[i], l[j] = l[j], l[i] })
				}
			}
			src := "package p;\n" + strings.Join(top, "\n") + "\n" + strings.Join(typedefs, "\n") +
				"\nclass W extends W::C" + itoa(n-1) + "; " + strings.Join(nested, " ") + " endclass\nendpackage\n" +
				"module m; p::W w; int i; initial begin w = new; i = w.nope; end endmodule\n"
			_, m := modelOf([2]string{"t.sv", src})
			if classes := n + 4; m.baseWork != classes {
				t.Errorf("n=%d order %d: %d resolutions for %d classes", n, order, m.baseWork, classes)
			}
			got, rep := baseTable(m), reportedIn(m, false)
			if order == 0 {
				table, reported = got, rep
				continue
			}
			if !maps.Equal(got, table) {
				t.Errorf("n=%d order %d: table differs:\n%v\n%v", n, order, got, table)
			}
			if !slices.Equal(rep, reported) {
				t.Errorf("n=%d order %d: reported %q, first %q", n, order, rep, reported)
			}
		}
	}
}
