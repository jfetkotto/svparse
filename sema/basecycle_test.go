package sema

import (
	"strings"
	"testing"
	"time"

	"github.com/jfetkotto/svparse/v2/ast"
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
