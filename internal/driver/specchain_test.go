package driver

import (
	"context"
	"fmt"
	"runtime/debug"
	"slices"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/elab"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/sema"
)

const (
	typeLoop   = "%s is defined in terms of itself (6.18)"
	memberLoop = "member %s depends on %s, the type it is a member of (6.18)"
	paramLoop  = "parameter %q depends on itself (6.20.1)"
)

// specializationLoops are class members defined in terms of themselves through
// a specialization (LRM 6.18, 8.25), with the errors each has. Every one used
// to overflow the stack, or make a string too large, which ends the process.
var specializationLoops = []struct {
	name, src string
	want      []string
}{
	{"other value", `class C #(int i = 0); typedef C#(1)::A A; endclass module m; C c; endmodule`, loops("type A")},
	{"same value", `class C #(int i = 0); typedef C#(0)::A A; endclass module m; C c; endmodule`, loops("type A")},
	{"own value", `class C #(int i = 0); typedef C#(i)::A A; endclass module m; C#(2)::A x; endmodule`, loops("type A")},
	{"no use", `class C #(int i = 0); typedef C#(1)::A A; endclass module m; endmodule`, loops("type A")},
	{"value that grows", `class C #(int i = 0); typedef C#(i+1)::A A; endclass module m; C#(2)::A x; endmodule`, loops("type A")},
	{"value that alternates", `class C #(int i = 0); typedef C#(1-i)::A A; endclass module m; C#(2)::A x; endmodule`, loops("type A")},
	{"string that grows", `class C #(string s = "ab"); typedef C#({s,s,s,s})::A A; endclass module m; C c; endmodule`, loops("type A")},
	{"type that grows", `class C #(type T = int); typedef C#(C#(T))::A A; endclass module m; C#(byte)::A x; endmodule`, loops("type A")},
	{"typedef type that grows", `class C #(type T = int); typedef T q[$]; typedef C#(q)::A A; endclass module m; C#(byte)::A x; endmodule`, loops("type A")},
	{"value given by itself", `class C #(int i = 0); typedef C#($bits(C#(i+1)::A))::A A; endclass module m; C#(2)::A x; endmodule`, loops("type A")},
	{"two classes", `typedef class D; class C #(int i = 0); typedef D#(i+1)::B A; endclass class D #(int i = 0); typedef C#(i+1)::A B; endclass module m; C#(3)::A x; endmodule`, loops("type A", "type B")},
	{"three classes", `typedef class D; typedef class E; class C #(int i = 0); typedef D#(i)::B A; endclass class D #(int i = 0); typedef E#(i)::X B; endclass class E #(int i = 0); typedef C#(i)::A X; endclass module m; D d; endmodule`, loops("type A", "type B", "type X")},
	{"class with no parameters between", `typedef class C; class D; typedef C#(1)::A B; endclass class C #(int i = 0); typedef D::B A; endclass module m; C#(3)::A x; D::B y; endmodule`, loops("type A", "type B")},
	{"ends by a value", `typedef class D; class C #(int i = 0); typedef D#(i)::B A; endclass class D #(int i = 0); typedef logic [((i <= 0) ? 0 : $bits(C#(i-1)::A)) : 0] B; endclass module m; C#(3)::A x; endmodule`, loops("type A", "type B")},
	{"through a base", `typedef class D; class C #(int i = 0) extends D#(i); endclass class D #(int i = 0); typedef C#(i)::A A; endclass module m; C#(2)::A x; endmodule`, loops("type A")},
	{"nested class", `class O #(int i = 0); class N #(int j = 0); typedef O#(i+1)::N#(j+1)::A A; endclass endclass module m; O#(3)::N#(4)::A x; endmodule`, loops("type A")},
	{"package", `package p; class C #(int i = 0); typedef p::C#(i+1)::A A; endclass typedef C#(1)::A X; endpackage module m; p::X x; p::C c; endmodule`, loops("type A")},
	{"typedef of a module", `module m; typedef class C; typedef C#(1)::A X; class C #(int i = 0); typedef X A; endclass C#(2)::A y; X z; endmodule`, loops("type A", "type X")},
	{"interface type", `interface f #(int i = 0); class C #(int j = 0); typedef C#(j+1)::A A; endclass typedef C#(i)::A T; endinterface module s(f p); typedef p.T T; T x; endmodule module m; f #(3) u(); s v(u); endmodule`, loops("type A")},
	{"generate block", `module m; for (genvar g = 0; g < 3; g++) begin : b class C #(int i = g); typedef C#(i+1)::A A; endclass C#(g)::A x; end endmodule`, loops("type A")},
	{"module type parameter", `class C #(int i = 0); typedef C#(i+1)::A A; endclass module n #(type T = C#(1)::A)(); T x; endmodule module m; n u(); n #(C#(2)::A) v(); endmodule`, loops("type A")},
	{"struct member", `class C #(int i = 0); typedef struct { int a; C#(i+1)::S x; } S; endclass module m; C#(2)::S s; endmodule`, []string{fmt.Sprintf(memberLoop, "x", "S")}},
	{"every way round", `class C #(int i = 0); typedef struct { C#((2*i+1)%32)::S x; C#((2*i+2)%32)::S y; } S; endclass module m; C#(2)::S s; endmodule`, []string{fmt.Sprintf(memberLoop, "x", "S"), fmt.Sprintf(memberLoop, "y", "S")}},
	{"packed dimension", `class C #(int i = 0); typedef logic [$bits(C#(i+1)::A):0] A; endclass module m; C#(2)::A s; endmodule`, loops("type A")},
	{"unpacked dimension", `class C #(int i = 0); typedef int A [$bits(C#(1)::A)]; endclass module m; C#(2)::A s; endmodule`, loops("type A")},
	{"queue", `class C #(int i = 0); typedef C#(i+1)::A A [$]; endclass module m; C#(2)::A s; endmodule`, loops("type A")},
	{"index type", `class C #(int i = 0); typedef int A [C#(i+1)::A]; endclass module m; C#(2)::A s; endmodule`, loops("type A")},
	{"enum base", `class C #(int i = 0); typedef enum logic [$bits(C#(i+1)::A):0] {X} A; endclass module m; C#(2)::A s; endmodule`, loops("type A")},
	{"enum value", `class C #(int i = 0); typedef enum int {X = $bits(C#(i+1)::A)} A; endclass module m; C#(2)::A s; endmodule`, loops("type A")},
	{"type operator", `class C #(int i = 0); typedef type(C#(i+1)::A) A; endclass module m; C#(2)::A s; endmodule`, loops("type A")},
	{"cast", `class C #(int i = 0); typedef logic [C#(i+1)::A'(1):0] A; endclass module m; C#(2)::A s; endmodule`, loops("type A")},
	{"argument of a method", `class C #(int i = 0); typedef C#(i+1)::A A; function void f(A x); endfunction endclass module m; C c; endmodule`, loops("type A")},
	{"return type of a method", `class C #(int i = 0); static function C#(i+1)::A f(); endfunction typedef C#(i+1)::A A; endclass module m; initial void'(C#(1)::f()); endmodule`, loops("type A")},
	{"type given to another class", `class W #(type T = int); typedef T X; endclass class C #(int i = 0); typedef W#(C#(i+1)::A)::X A; endclass module m; C#(2)::A x; endmodule`, loops("type A")},
	{"value given to another class", `class W #(int w = 1); typedef logic [w-1:0] X; endclass class C #(int i = 0); typedef W#($bits(C#(i+1)::A))::X A; endclass module m; C c; endmodule`, loops("type A")},
	{"localparam", `class C #(int i = 0); localparam int V = $bits(C#(i+1)::A); typedef logic [V-1:0] A; endclass module m; C#(1)::A x; endmodule`, loops("type A")},
	{"localparam and another class", `typedef class D; class C #(int i = 0); localparam int V = (i <= 0) ? 1 : $bits(D#(i-1)::B); typedef logic [V-1:0] A; endclass class D #(int i = 0); typedef C#(i)::A B; endclass module m; C#(3)::A x; endmodule`, loops("type A", "type B")},
	{"parameter left at its default", `class C #(int i = 0, int j = $bits(C#(i+1)::A)); typedef logic [j:0] A; endclass module m; C#(2)::A x; endmodule`, loops("type A")},
	{"type of a parameter", `typedef class C; class D; typedef C#(1)::A B; endclass class C #(int i = 0, D::B j = 0); typedef logic [j:0] A; endclass module m; C#(1,2)::A x; endmodule`, loops("type A")},
	{"return type of another class", `typedef class C; class D; static function C#(1)::A f(); endfunction endclass class C #(int i = 0); typedef logic [$bits(D::f()):0] A; endclass module m; C#(3)::A x; endmodule`, loops("type A")},
	{"variable of another class", `typedef class C; class D; static C#(1)::A v; endclass class C #(int i = 0); typedef logic [$bits(D::v):0] A; endclass module m; C#(3)::A x; endmodule`, loops("type A")},
	{"type parameter default", `class C #(int i = 0, type T = C#(i+1)::A); typedef int A; endclass module m; C#(2)::A x; endmodule`, loops("parameter T")},
	{"two type parameter defaults", `typedef class D; class C #(int i = 0, type T = D#(i)::A); typedef int A; endclass class D #(int i = 0, type U = C#(i)::A); typedef int A; endclass module m; C#(2)::A x; endmodule`, loops("parameter T", "parameter U")},
	{"declared type of a parameter", `class C #(int i = 0, logic [$bits(C#(1,2)::A):0] j = 0); typedef int A; endclass module m; C#(2,3)::A x; endmodule`, loops("parameter j")},
	{"handle in the type of a parameter", `typedef class C; class D; static C#(1) h; endclass class C #(int i = 0, logic [$bits(D::h.v):0] j = 0); logic v; endclass module m; C#(3) c; int y = $bits(c.v); endmodule`, loops("parameter j")},
	{"value of a parameter", `typedef class C; class D; localparam int V = C#(1)::V; endclass class C #(int i = 0); localparam int V = D::V; endclass module m; localparam int X = C#(3)::V; endmodule`, []string{fmt.Sprintf(paramLoop, "V")}},
	{"value of a parameter of a module", `module m; typedef class C; localparam int X = C#(1)::V; class C #(int i = 0); localparam int V = X; endclass logic [X:0] y; endmodule`, []string{fmt.Sprintf(paramLoop, "V")}},
	{"value given by the parameter", `typedef class C; class D; localparam int V = C#(C#(1)::V)::V; endclass class C #(int i = 0); localparam int V = D::V + i; endclass module m; localparam int X = D::V; endmodule`, []string{fmt.Sprintf(paramLoop, "V")}},
}

func loops(what ...string) (out []string) {
	for _, w := range what {
		out = append(out, fmt.Sprintf(typeLoop, w))
	}
	return out
}

// loopShapes are the sources of specializationLoops.
func loopShapes() (out []string) {
	for _, tc := range specializationLoops {
		out = append(out, tc.src)
	}
	return out
}

// followedOnce are legal: what a specialization names of itself, or of
// another one of its class, does not need itself.
var followedOnce = map[string]string{
	"handle to another specialization":   `class C #(int i = 0); C#(1) next; endclass module m; C c; C#(1) d; initial begin c = new; c.next = d; end endmodule`,
	"handles without end":                `class C #(int i = 0); C#(i+1) next; endclass module m; C c; initial c = new; endmodule`,
	"typedef of itself":                  `class C #(type T = int); typedef C#(T) this_type; static this_type me; static function this_type get(); if (me == null) me = new; return me; endfunction endclass module m; C#(byte)::this_type c; initial c = C#(byte)::get(); endmodule`,
	"typedef of handles without end":     `class C #(int i = 0); typedef C#(i+1) next_t; next_t n; endclass module m; C c; C#(3)::next_t d; initial d = null; endmodule`,
	"typedef of types without end":       `class C #(type T = int); typedef C#(C#(T)) next_t; next_t n; endclass module m; C#(byte)::next_t d; initial d = null; endmodule`,
	"member of another specialization":   `class C #(int i = 0); typedef logic [i:0] V; typedef C#(7)::V A; endclass module m; C#(2)::A x; if ($bits(C#(2)::A) != 8) $error("w"); endmodule`,
	"chain through specializations":      `class C #(int i = 0); typedef C#(1)::B A; typedef C#(2)::D B; typedef logic [i:0] D; endclass module m; C#(3)::A x; if ($bits(C#(3)::A) != 3) $error("w"); endmodule`,
	"struct of another specialization":   `class C #(int i = 0); typedef struct { C#(1)::B b; } A; typedef logic [i:0] B; endclass module m; C#(3)::A x; if ($bits(C#(3)::A) != 2) $error("w"); endmodule`,
	"one class around itself":            `class W #(type T = int); typedef T X; endclass module m; W#(W#(W#(byte)::X)::X)::X x; if ($bits(W#(W#(W#(byte)::X)::X)::X) != 8) $error("w"); endmodule`,
	"one class around itself in a class": `class W #(int w = 1); typedef logic [w-1:0] X; endclass class C #(int i = 0); typedef W#($bits(W#(i+1)::X))::X A; endclass module m; C#(4)::A x; if ($bits(C#(4)::A) != 5) $error("w"); endmodule`,
	"default that the reference gives":   `class C #(int i = $bits(C#(1)::A)); typedef logic [i:0] A; endclass module m; C c; C#(3)::A x; if ($bits(C#(3)::A) != 4) $error("w"); endmodule`,
	"second default":                     `class C #(int a = 1, int b = $bits(C#(a, 4)::A)); typedef logic [b-1:0] A; endclass module m; C#(2)::A x; if ($bits(C#(2)::A) != 4) $error("w"); endmodule`,
	"type default that is given":         `class C #(int i = 0, type T = C#(1, byte)::A); typedef T A; endclass module m; C#(2)::A x; if ($bits(C#(2)::A) != 8) $error("w"); endmodule`,
	"value that ends in a function":      `typedef class C; class D; static function int g(int n); if (n == 3) return C#(1)::V; return 7; endfunction endclass class C #(int i = 0); localparam int V = D::g(i); endclass module m; localparam int X = C#(3)::V; if (X != 7) $error("x"); endmodule`,
	"base given the class":               `class B #(type T = int); typedef T Q; T t; endclass class C extends B#(C); endclass module m; C c; C::Q q; initial begin c = new; q = c; end endmodule`,
	"factory registration":               `class reg_t #(type T = int, string N = "x"); typedef reg_t#(T,N) this_type; static this_type me; static function T create(); T o; o = new; return o; endfunction endclass class K; typedef reg_t#(K,"K") type_id; static function type_id get_type(); return null; endfunction endclass module m; K k; initial k = K::type_id::create(); endmodule`,
	"pool of a pool":                     `class pool #(type K = int, type T = int); typedef pool#(K,T) this_type; T p[K]; static protected this_type g; endclass class opool #(type K = int, type T = int) extends pool#(K,T); typedef opool#(K,T) this_type; endclass module m; opool#(string,byte) x; opool#(string,byte)::this_type y; initial y = x; endmodule`,
	"struct with a handle":               `class N #(type T = int); typedef struct { N#(T) h; T v; } S; S s; typedef S Q[$]; endclass module m; N#(byte)::S s; N#(byte)::Q q; initial begin s.v = 1; q.push_back(s); end endmodule`,
}

// specMessages is every error of src, checked and elaborated, in order of
// message. The units of src are compiled as they are listed.
func specMessages(t *testing.T, queryFirst bool, srcs ...string) (out []string) {
	t.Helper()
	c := sema.NewCompilation(sema.Options{SingleUnit: true})
	var files []*ast.File
	for i, src := range srcs {
		name := fmt.Sprintf("c%d.sv", i)
		toks, _ := preprocessor.Preprocess(name, src, nil)
		f, errs := parser.Parse(name, toks)
		if len(errs) != 0 {
			t.Fatalf("%s\n%v", src, errs)
		}
		c.AddFile(f)
		files = append(files, f)
	}
	m := c.Model()
	if queryFirst {
		for _, f := range files {
			query(m, f)
			queryFromEnd(m, f)
		}
	}
	ds := append(m.CheckStatements(), m.CheckNames()...)
	_, eds := elab.Elaborate(context.Background(), c, elab.Options{CheckAssignments: true})
	for _, d := range append(ds, eds...) {
		if s := fmt.Sprintf("%s (%s)", d.Message, d.Clause); !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	slices.Sort(out)
	return out
}

func TestMembersThatNeedThemselvesThroughASpecialization(t *testing.T) {
	// A regression should end the test quickly, not after a stack of 1 GB.
	defer debug.SetMaxStack(debug.SetMaxStack(64 << 20))
	for _, tc := range specializationLoops {
		t.Run(tc.name, func(t *testing.T) {
			if got := specMessages(t, false, tc.src); !slices.Equal(got, tc.want) {
				t.Errorf("%s\ngot  %q\nwant %q", tc.src, got, tc.want)
			}
			if got := specMessages(t, true, tc.src); !slices.Equal(got, tc.want) {
				t.Errorf("after queries: %s\ngot  %q\nwant %q", tc.src, got, tc.want)
			}
			// The classes in a package of a file of its own, before the module
			// or after it.
			classes, use, ok := strings.Cut(tc.src, " module m;")
			if !ok || strings.Contains(classes, "module") || strings.Contains(classes, "package") || strings.Contains(classes, "interface") || classes == "" {
				return
			}
			pkg, mod := "package p; "+classes+" endpackage", "module m; import p::*;"+use
			for _, files := range [][]string{{pkg, mod}, {mod, pkg}} {
				if got := specMessages(t, false, files...); !slices.Equal(got, tc.want) {
					t.Errorf("files %q\ngot  %q\nwant %q", files, got, tc.want)
				}
			}
		})
	}
}

func TestSpecializationsThatNameThemselvesWithoutNeedingThemselves(t *testing.T) {
	defer debug.SetMaxStack(debug.SetMaxStack(64 << 20))
	for name, src := range followedOnce {
		t.Run(name, func(t *testing.T) {
			if got := specMessages(t, false, src); len(got) != 0 {
				t.Errorf("%s\ngot %q", src, got)
			}
			if got := specMessages(t, true, src); len(got) != 0 {
				t.Errorf("after queries: %s\ngot %q", src, got)
			}
		})
	}
}

// A long way round through many classes is found too, without the work growing
// out of hand on the way.
func TestSpecializationLoopThroughManyClasses(t *testing.T) {
	const n = 300
	var b strings.Builder
	for k := range n {
		fmt.Fprintf(&b, "typedef class K%d;\n", k)
	}
	for k := range n {
		fmt.Fprintf(&b, "class K%d #(int i = 0); typedef struct { K%d#(i+1)::A x; K%[2]d#(i+2)::A y; } A; endclass\n", k, (k+1)%n)
	}
	b.WriteString("module m; K0#(1)::A x; endmodule\n")
	if got := specMessages(t, false, b.String()); len(got) != 2 {
		t.Errorf("got %q", got)
	}
}
