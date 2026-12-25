package driver

import (
	"context"
	"fmt"
	"regexp"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/elab"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/sema"
)

const (
	typeLoop   = "%s is defined in terms of itself (6.18)"
	memberLoop = "member %s depends on %s, the type it is a member of (6.18)"
	valueLoop  = "type %s is defined in terms of itself with these parameter values (6.18)"
	paramLoop  = "parameter %q depends on itself (6.20.1)"
	// tooDeep is a limit of this tool, not a rule, so it cites none.
	tooDeep = "working out %s takes more specializations of classes than svparse follows, 1024 nested in each other and 65536 in all, or strings too long for it ()"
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
	{"parameter left at its default", `class C #(int i = 0, int j = $bits(C#(i+1)::A)); typedef logic [j:0] A; endclass module m; C#(2)::A x; endmodule`, loops("parameter j")},
	{"type of a parameter", `typedef class C; class D; typedef C#(1)::A B; endclass class C #(int i = 0, D::B j = 0); typedef logic [j:0] A; endclass module m; C#(1,2)::A x; endmodule`, loops("type A")},
	{"return type of another class", `typedef class C; class D; static function C#(1)::A f(); endfunction endclass class C #(int i = 0); typedef logic [$bits(D::f()):0] A; endclass module m; C#(3)::A x; endmodule`, loops("type A")},
	{"variable of another class", `typedef class C; class D; static C#(1)::A v; endclass class C #(int i = 0); typedef logic [$bits(D::v):0] A; endclass module m; C#(3)::A x; endmodule`, loops("type A")},
	{"type parameter default", `class C #(int i = 0, type T = C#(i+1)::A); typedef int A; endclass module m; C#(2)::A x; endmodule`, loops("parameter T")},
	{"two type parameter defaults", `typedef class D; class C #(int i = 0, type T = D#(i)::A); typedef int A; endclass class D #(int i = 0, type U = C#(i)::A); typedef int A; endclass module m; C#(2)::A x; endmodule`, loops("parameter T", "parameter U")},
	{"declared type of a parameter", `class C #(int i = 0, logic [$bits(C#(1,2)::A):0] j = 0); typedef int A; endclass module m; C#(2,3)::A x; endmodule`, loops("parameter j")},
	{"handle in the type of a parameter", `typedef class C; class D; static C#(1) h; endclass class C #(int i = 0, logic [$bits(D::h.v):0] j = 0); logic v; endclass module m; C#(3) c; int y = $bits(c.v); endmodule`, loops("parameter j")},
	{"value of a parameter", `typedef class C; class D; localparam int V = C#(1)::V; endclass class C #(int i = 0); localparam int V = D::V; endclass module m; localparam int X = C#(3)::V; endmodule`, []string{fmt.Sprintf(paramLoop, "V")}},
	{"value of a parameter of a module", `module m; typedef class C; localparam int X = C#(1)::V; class C #(int i = 0); localparam int V = X; endclass logic [X:0] y; endmodule`, []string{fmt.Sprintf(paramLoop, "V")}},
	{"one class ended by a value", `class C #(int i = 0); typedef logic [((i <= 0) ? 0 : $bits(C#(i-1)::A)):0] A; endclass module m; C#(3)::A x; endmodule`, loops("type A")},
	{"same specialization", `class C #(int i = 0); typedef struct packed { logic a; C#(i)::A b; } A; endclass module m; C#(2)::A x; if ($bits(x) != 2) $error("w"); endmodule`, []string{fmt.Sprintf(memberLoop, "b", "A")}},
	{"function without end", `class C #(int i = 0); static function int f(); return $bits(C#(i+1)::A) + 1; endfunction localparam int F = f(); typedef logic [F-1:0] A; endclass module m; C#(3)::A x; if ($bits(x) != 4) $error("w"); endmodule`, []string{fmt.Sprintf(tooDeep, "A")}},
	{"function without end from one value", `class C #(int i = 0); static function int f(); if (i <= 7) return 1; return $bits(C#(i+1)::A) + 1; endfunction localparam int F = f(); typedef logic [F-1:0] A; endclass module m; C#(8)::A x; endmodule`, []string{fmt.Sprintf(tooDeep, "A")}},
	{"function without end from one value, sized", `class C #(int i = 0); static function int f(); if (i <= 7) return 1; return $bits(C#(i+1)::A) + 1; endfunction localparam int F = f(); typedef logic [F-1:0] A; endclass module m; C#(8)::A x; if ($bits(x) == 3) $error("w"); endmodule`, []string{fmt.Sprintf(tooDeep, "A")}},
	{"function that needs its own value", `class C #(int i = 0); static function int f(); if (i == 3) return $bits(C#(3)::A); return 1; endfunction localparam int F = f(); typedef logic [F-1:0] A; endclass module m; C#(2)::A x; C#(3)::A y; if ($bits(y) == 3) $error("w"); endmodule`, []string{fmt.Sprintf(valueLoop, "A")}},
	{"member of a handle", `class C #(int i = 0); static function int f(); if (i <= 7) return 1; return $bits(C#(i+1)::A) + 1; endfunction localparam int F = f(); typedef logic [F-1:0] A; A v; endclass module m; C#(8) c; if ($bits(c.v) == 3) $error("w"); endmodule`, []string{fmt.Sprintf(tooDeep, "v")}},
	{"argument of the base", `class B #(type T = int); typedef T A; endclass class C #(int i = 0) extends B#(C#(i+1)::A); endclass module m; C#(2)::A x; endmodule`, loops("type A")},
	{"size given to the base", `class D #(int w = 1); typedef logic [w-1:0] A; endclass class C #(int i = 0) extends D#($bits(C#(i+1)::A)); endclass module m; C#(2)::A x; endmodule`, loops("type A")},
	{"value used in a module only", `class C #(int i = 0); localparam int V = C#(i+1)::V; endclass module m; logic [C#(2)::V:0] x; endmodule`, []string{fmt.Sprintf(paramLoop, "V")}},
	{"value of two classes, used in a module only", `typedef class E; class D; localparam int V = E::V; endclass class E; localparam int V = D::V + 1; endclass module m; logic [D::V:0] x; endmodule`, []string{fmt.Sprintf(paramLoop, "V")}},
	{"value given by the parameter", `typedef class C; class D; localparam int V = C#(C#(1)::V)::V; endclass class C #(int i = 0); localparam int V = D::V + i; endclass module m; localparam int X = D::V; endmodule`, []string{fmt.Sprintf(paramLoop, "V")}},
}

func loops(what ...string) (out []string) {
	for _, w := range what {
		out = append(out, fmt.Sprintf(typeLoop, w))
	}
	return out
}

// loopShapes are the sources of specializationLoops, followedOnce and
// guardedForms.
func loopShapes() (out []string) {
	for _, tc := range specializationLoops {
		out = append(out, tc.src)
	}
	for _, src := range followedOnce {
		out = append(out, src)
	}
	for _, tc := range guardedForms {
		out = append(out, "class C #(int i = 5); "+strings.Replace(tc.body, "G ", nextOne+" ", 1)+" endclass module m; C#(3)::A x; endmodule")
	}
	return out
}

// followedOnce are legal: what a specialization names of itself, or of
// another one of its class, does not need itself.
var followedOnce = map[string]string{
	"handle to another specialization":           `class C #(int i = 0); C#(1) next; endclass module m; C c; C#(1) d; initial begin c = new; c.next = d; end endmodule`,
	"handles without end":                        `class C #(int i = 0); C#(i+1) next; endclass module m; C c; initial c = new; endmodule`,
	"typedef of itself":                          `class C #(type T = int); typedef C#(T) this_type; static this_type me; static function this_type get(); if (me == null) me = new; return me; endfunction endclass module m; C#(byte)::this_type c; initial c = C#(byte)::get(); endmodule`,
	"typedef of handles without end":             `class C #(int i = 0); typedef C#(i+1) next_t; next_t n; endclass module m; C c; C#(3)::next_t d; initial d = null; endmodule`,
	"typedef of types without end":               `class C #(type T = int); typedef C#(C#(T)) next_t; next_t n; endclass module m; C#(byte)::next_t d; initial d = null; endmodule`,
	"member of another specialization":           `class C #(int i = 0); typedef logic [i:0] V; typedef C#(7)::V A; endclass module m; C#(2)::A x; if ($bits(C#(2)::A) != 8) $error("w"); endmodule`,
	"chain through specializations":              `class C #(int i = 0); typedef C#(1)::B A; typedef C#(2)::D B; typedef logic [i:0] D; endclass module m; C#(3)::A x; if ($bits(C#(3)::A) != 3) $error("w"); endmodule`,
	"struct of another specialization":           `class C #(int i = 0); typedef struct { C#(1)::B b; } A; typedef logic [i:0] B; endclass module m; C#(3)::A x; if ($bits(C#(3)::A) != 2) $error("w"); endmodule`,
	"one class around itself":                    `class W #(type T = int); typedef T X; endclass module m; W#(W#(W#(byte)::X)::X)::X x; if ($bits(W#(W#(W#(byte)::X)::X)::X) != 8) $error("w"); endmodule`,
	"one class around itself in a class":         `class W #(int w = 1); typedef logic [w-1:0] X; endclass class C #(int i = 0); typedef W#($bits(W#(i+1)::X))::X A; endclass module m; C#(4)::A x; if ($bits(C#(4)::A) != 5) $error("w"); endmodule`,
	"default that the reference gives":           `class C #(int i = $bits(C#(1)::A)); typedef logic [i:0] A; endclass module m; C c; C#(3)::A x; if ($bits(C#(3)::A) != 4) $error("w"); endmodule`,
	"untyped default":                            `class C #(j = $bits(C#(0)::A)); typedef logic [j:0] A; endclass module m; C#(3)::A x; if ($bits(x) != 4) $error("w"); C#()::A y; if ($bits(y) != 2) $error("w"); endmodule`,
	"two untyped defaults":                       `typedef class D; class C #(j = $bits(D#(0)::B)); typedef logic [j:0] A; endclass class D #(k = $bits(C#(1)::A)); typedef logic [k:0] B; endclass module m; C#()::A x; if ($bits(x) != 2) $error("w"); D#()::B y; if ($bits(y) != 3) $error("w"); endmodule`,
	"second default":                             `class C #(int a = 1, int b = $bits(C#(a, 4)::A)); typedef logic [b-1:0] A; endclass module m; C#(2)::A x; if ($bits(C#(2)::A) != 4) $error("w"); endmodule`,
	"type default that is given":                 `class C #(int i = 0, type T = C#(1, byte)::A); typedef T A; endclass module m; C#(2)::A x; if ($bits(C#(2)::A) != 8) $error("w"); endmodule`,
	"value that ends in a function":              `typedef class C; class D; static function int g(int n); if (n == 3) return C#(1)::V; return 7; endfunction endclass class C #(int i = 0); localparam int V = D::g(i); endclass module m; localparam int X = C#(3)::V; if (X != 7) $error("x"); endmodule`,
	"base given the class":                       `class B #(type T = int); typedef T Q; T t; endclass class C extends B#(C); endclass module m; C c; C::Q q; initial begin c = new; q = c; end endmodule`,
	"factory registration":                       `class reg_t #(type T = int, string N = "x"); typedef reg_t#(T,N) this_type; static this_type me; static function T create(); T o; o = new; return o; endfunction endclass class K; typedef reg_t#(K,"K") type_id; static function type_id get_type(); return null; endfunction endclass module m; K k; initial k = K::type_id::create(); endmodule`,
	"pool of a pool":                             `class pool #(type K = int, type T = int); typedef pool#(K,T) this_type; T p[K]; static protected this_type g; endclass class opool #(type K = int, type T = int) extends pool#(K,T); typedef opool#(K,T) this_type; endclass module m; opool#(string,byte) x; opool#(string,byte)::this_type y; initial y = x; endmodule`,
	"cons":                                       `class W #(int w = 1); typedef logic [w-1:0] A; endclass class Nil; logic [7:0] v; endclass class Cons #(type Tl = Nil); static Tl t; typedef W#($bits(t.v) + 8)::A D; D v; endclass module m; Cons#(Cons#(Nil)) c; if ($bits(c.v) != 24) $error("w"); if ($bits(Cons#(Cons#(Cons#(Nil)))::D) != 32) $error("w"); endmodule`,
	"cons with no typedef":                       `class Nil; logic [7:0] v; endclass class Cons #(type Tl = Nil); static Tl t; logic [$bits(t.v)+7:0] v; endclass module m; Cons#(Cons#(Nil)) c; if ($bits(c.v) != 24) $error("w"); endmodule`,
	"cons of a struct":                           `class Nil; struct packed { logic [7:0] a; } v; endclass class Cons #(type Tl = Nil); static Tl t; typedef type(t.v) P; typedef struct packed { P p; logic [7:0] h; } S; S v; endclass module m; Cons#(Cons#(Nil)) c; if ($bits(c.v) != 24) $error("w"); endmodule`,
	"cons with a second parameter":               `class W #(int w = 1, type T = logic [w-1:0]); typedef T A; endclass class Nil; logic [7:0] v; endclass class Cons #(int k = 1, type Tl = Nil); static Tl t; typedef W#($bits(t.v) + k)::A D; D v; endclass module m; Cons#(2, Cons#(3, Nil)) c; if ($bits(c.v) != 13) $error("w"); endmodule`,
	"cons through a handle of another class":     `class W #(int w = 1); typedef logic [w-1:0] A; endclass class Nil; logic [7:0] v; endclass class Cons #(type Tl = Nil); static Tl t; typedef W#($bits(t.v) + 8)::A D; D v; endclass class H; static Cons#(Cons#(Nil)) h; typedef logic [$bits(h.v)-1:0] A; endclass module m; H::A x; if ($bits(x) != 24) $error("w"); endmodule`,
	"pair of pairs":                              `class Leaf; logic [2:0] v; endclass class Pair #(type X = Leaf, type Y = Leaf); static X x; static Y y; typedef logic [$bits(x.v)+$bits(y.v)-1:0] A; A v; endclass module n #(int w = 1)(); if (w != 9) $error("w"); endmodule module m; Pair#(Pair#(Leaf,Leaf),Leaf) c; n #($bits(c.v)) u(); endmodule`,
	"function down from 0":                       `class C #(int i = 0); static function int f(); if (i <= 0) return 1; return $bits(C#(i-1)::A) + 1; endfunction localparam int F = f(); typedef logic [F-1:0] A; endclass module m; C#(0)::A x; if ($bits(x) != 1) $error("w"); endmodule`,
	"function down from 3":                       `class C #(int i = 0); static function int f(); if (i <= 0) return 1; return $bits(C#(i-1)::A) + 1; endfunction localparam int F = f(); typedef logic [F-1:0] A; endclass module m; C#(3)::A x; if ($bits(x) != 4) $error("w"); endmodule`,
	"function down from 100":                     `class C #(int i = 0); static function int f(); if (i <= 0) return 1; return $bits(C#(i-1)::A) + 1; endfunction localparam int F = f(); typedef logic [F-1:0] A; endclass module m; C#(100)::A x; if ($bits(x) != 101) $error("w"); endmodule`,
	"function down to one value":                 `class C #(int i = 0); static function int f(); if (i == 0) return 1; return $bits(C#(i-1)::A) + 1; endfunction localparam int F = f(); typedef logic [F-1:0] A; endclass module m; C#(3)::A x; if ($bits(x) != 4) $error("w"); endmodule`,
	"function up from the default":               `class C #(int i = 0); static function int f(); if (i > 5) return 1; return $bits(C#(i+1)::A) + 1; endfunction localparam int F = f(); typedef logic [F-1:0] A; endclass module m; C#(3)::A x; if ($bits(x) != 4) $error("w"); C#()::A y; if ($bits(y) != 7) $error("w"); endmodule`,
	"function of two smaller ones":               `class C #(int i = 0); static function int f(); if (i <= 0) return 1; return $bits(C#(i-1)::A) + $bits(C#(i/2)::A); endfunction localparam int F = f(); typedef logic [F-1:0] A; endclass module m; C#(3)::A x; C#(2)::A y; if ($bits(x) != 6 || $bits(y) != 4) $error("w"); endmodule`,
	"function without end not used":              `class C #(int i = 0); static function int f(); if (i <= 7) return 1; return $bits(C#(i+1)::A) + 1; endfunction localparam int F = f(); typedef logic [F-1:0] A; endclass module m; C#(7)::A x; if ($bits(x) != 1) $error("w"); endmodule`,
	"base given another class's type":            `class B #(type T = int); typedef T A; typedef int Q; endclass class C #(int i = 0) extends B#(B#(byte)::A); endclass module m; C#(2)::A x; endmodule`,
	"local parameter counted down":               `class F #(int n = 4); localparam int V = (n <= 1) ? 1 : n * F#(n-1)::V; endclass module m; F#(2) f; endmodule`,
	"classes that print alike":                   `package p; class X; logic [7:0] v; endclass endpackage package q; class Box #(type T = int); static T t; typedef logic [$bits(t.v):0] A; A v; endclass class X; static Box#(p::X) h; typedef logic [$bits(h.v)-1:0] A; A v; endclass endpackage module m; q::Box#(q::X) b; if ($bits(b.v) != 10) $error("w"); endmodule`,
	"classes that print alike, sized by another": `package p; class X; logic [7:0] v; endclass endpackage package r; class W #(int w = 1); typedef logic [w-1:0] A; endclass endpackage package q; class Box #(type T = int); static T t; typedef r::W#($bits(t.v)+1)::A A; A v; endclass class X; static Box#(p::X) h; typedef r::W#($bits(h.v))::A A; A v; endclass endpackage module m; q::Box#(q::X) b; if ($bits(b.v) != 10) $error("w"); endmodule`,
	"struct with a handle":                       `class N #(type T = int); typedef struct { N#(T) h; T v; } S; S s; typedef S Q[$]; endclass module m; N#(byte)::S s; N#(byte)::Q q; initial begin s.v = 1; q.push_back(s); end endmodule`,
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

// recursionStack is the stack that following maxSpecRecursion references may
// take, with the race detector too. A regression ends the test there and not
// after 1 GB.
const recursionStack = 512 << 20

// inEveryOrder checks what src is reported for: in one go, after queries, and
// with its classes in a package of a file of its own, before the module or
// after it.
func inEveryOrder(t *testing.T, src string, want []string) {
	t.Helper()
	for _, queryFirst := range []bool{false, true} {
		if got := specMessages(t, queryFirst, src); !slices.Equal(got, want) {
			t.Errorf("queries first %v: %s\ngot  %q\nwant %q", queryFirst, src, got, want)
		}
	}
	classes, use, ok := strings.Cut(src, " module m;")
	if !ok || classes == "" || strings.Contains(classes, "module") || strings.Contains(classes, "package") || strings.Contains(classes, "interface") {
		return
	}
	pkg, mod := "package p; "+classes+" endpackage", "module m; import p::*;"+use
	for _, files := range [][]string{{pkg, mod}, {mod, pkg}} {
		if got := specMessages(t, false, files...); !slices.Equal(got, want) {
			t.Errorf("files %q\ngot  %q\nwant %q", files, got, want)
		}
	}
}

var valueCheck = regexp.MustCompile(`\$error\("[a-z]"\);`)

// proven makes each check of a value in src, "if (S != 4) $error("w");", also
// say when the value is right: one that is not known takes neither arm, and is
// not always reported. It returns the messages of a src that is all right.
func proven(src string) (string, []string) {
	var want []string
	src = valueCheck.ReplaceAllStringFunc(src, func(check string) string {
		n := len(want)
		want = append(want, fmt.Sprintf("$warning: right %d (20.10.1)", n))
		return fmt.Sprintf(`%s else $warning("right %d");`, check, n)
	})
	return src, want
}

func TestMembersThatNeedThemselvesThroughASpecialization(t *testing.T) {
	defer debug.SetMaxStack(debug.SetMaxStack(recursionStack))
	for _, tc := range specializationLoops {
		t.Run(tc.name, func(t *testing.T) { inEveryOrder(t, tc.src, tc.want) })
	}
}

func TestSpecializationsThatNameThemselvesWithoutNeedingThemselves(t *testing.T) {
	defer debug.SetMaxStack(debug.SetMaxStack(recursionStack))
	for name, src := range followedOnce {
		t.Run(name, func(t *testing.T) {
			src, want := proven(src)
			inEveryOrder(t, src, want)
		})
	}
}

// nextOne is what "G" stands for in guardedForms.
const nextOne = `static function int g(); return $bits(C#(i-1)::A); endfunction`

// guardedForms are classes whose A, for C#(3), needs that of C#(2) and so on
// down to C#(0), where a value ends it. bits is the size of C#(3)::A.
var guardedForms = []struct {
	name, body string
	bits       int
}{
	{"conditional", `G typedef logic [((i <= 0) ? 0 : g()):0] A;`, 4},
	{"conditional in a function", `G static function int f(); return (i <= 0) ? 0 : g(); endfunction typedef logic [f():0] A;`, 4},
	{"type in an arm in a function", `static function int f(); return (i <= 0) ? 0 : $bits(C#(i-1)::A); endfunction typedef logic [f():0] A;`, 4},
	{"type in an and in a function", `static function int f(); return i > 0 && $bits(C#(i-1)::A) > 0; endfunction typedef logic [f():0] A;`, 2},
	{"and", `G typedef logic [(i > 0 && g() > 0):0] A;`, 2},
	{"or", `G typedef logic [!(i <= 0 || g() == 0):0] A;`, 2},
	{"implication", `G typedef logic [!(i > 0 -> g() == 0):0] A;`, 2},
	{"localparam", `G localparam int L = (i <= 0) ? 1 : g() + 1; typedef logic [L-1:0] A;`, 4},
	{"guard in a localparam", `G localparam bit E = i <= 0; typedef logic [(E ? 0 : g()):0] A;`, 4},
	{"argument", `G static function int f(int a); return a; endfunction typedef logic [f((i <= 0) ? 0 : g()):0] A;`, 4},
	{"guard as an argument", `static function int g(int n); if (n <= 0) return 0; return $bits(C#(i-1)::A); endfunction typedef logic [g(i):0] A;`, 4},
	{"argument that the function leaves out", `G static function int f(bit e); return e ? 0 : g(); endfunction typedef logic [f(i <= 0):0] A;`, 4},
	{"if", `static function int g(); if (i <= 0) return 0; return $bits(C#(i-1)::A); endfunction typedef logic [g():0] A;`, 4},
	{"case", `static function int g(); case (i) 0: return 0; default: return $bits(C#(i-1)::A); endcase endfunction typedef logic [g():0] A;`, 4},
	{"inside", `static function int g(); if (i inside {[-9:0]}) return 0; return $bits(C#(i-1)::A); endfunction typedef logic [g():0] A;`, 4},
	{"for", `static function int g(); int s = 0; for (int j = 0; j < i; j++) s = $bits(C#(i-1)::A); return s; endfunction typedef logic [g():0] A;`, 4},
	{"while", `static function int g(); int s = 0; while (s == 0 && i > 0) s = $bits(C#(i-1)::A); return s; endfunction typedef logic [g():0] A;`, 4},
	{"repeat", `static function int g(); int s = 0; repeat (i > 0) s = $bits(C#(i-1)::A); return s; endfunction typedef logic [g():0] A;`, 4},
	{"value", `static function int g(); return $bits(C#(i-1)::A); endfunction localparam int V = (i <= 0) ? 0 : g(); typedef logic [V:0] A;`, 4},
}

// A class may be used only with values other than its defaults, so what is said
// of its declaration does not depend on them: "?:", "&&", "||" and "->" leave
// an operand out by its value (LRM 11.3.5), as a statement of a function does.
func TestDefaultsDecideNothingOfADeclaration(t *testing.T) {
	defer debug.SetMaxStack(debug.SetMaxStack(recursionStack))
	for _, i := range []string{" = 0", " = 1", " = 5", ""} {
		class := func(body string) string {
			return "class C #(int i" + i + "); " + strings.Replace(body, "G ", nextOne+" ", 1) + " endclass module m; "
		}
		for _, tc := range guardedForms {
			t.Run(tc.name+i, func(t *testing.T) {
				inEveryOrder(t, class(tc.body)+"endmodule", nil)
				src, want := proven(class(tc.body) + fmt.Sprintf(`C#(3)::A x; if ($bits(C#(3)::A) != %d) $error("w"); endmodule`, tc.bits))
				inEveryOrder(t, src, want)
			})
		}
		// A type written in an arm of the typedef itself is part of its
		// declaration, whichever arm is taken.
		t.Run("type in the typedef"+i, func(t *testing.T) {
			src := class(`typedef logic [((i <= 0) ? 0 : $bits(C#(i-1)::A)):0] A;`)
			inEveryOrder(t, src+"endmodule", loops("type A"))
			inEveryOrder(t, src+"C#(3)::A x; endmodule", loops("type A"))
		})
		// One that never ends is reported where it is used.
		t.Run("without end"+i, func(t *testing.T) {
			src := class(`G typedef logic [g():0] A;`)
			inEveryOrder(t, src+"endmodule", nil)
			inEveryOrder(t, src+"C#(3)::A x; endmodule", []string{fmt.Sprintf(tooDeep, "A")})
		})
	}
	// The default of a module that another gives a value is no more used.
	const mod = `class C #(int i = 5); ` + nextOne + ` static function int f(); return (i == 0) ? 0 : g(); endfunction typedef logic [f():0] A; endclass `
	src, want := proven(mod + `module n #(int N = -1); C#(N)::A x; if ($bits(x) != 4) $error("w"); endmodule module m; n #(3) u(); endmodule`)
	inEveryOrder(t, src, want)
	inEveryOrder(t, mod+`module m #(int N = -1); C#(N)::A x; endmodule`, []string{fmt.Sprintf(tooDeep, "A")})
}

// A name written before its declaration in the same scope is one declared
// further out (LRM 26.3), so a localparam of that name does not need itself.
// Where none is, it does.
func TestLocalparamsThatShadow(t *testing.T) {
	loop := func(names ...string) (out []string) {
		for _, n := range names {
			out = append(out, fmt.Sprintf(paramLoop, n))
		}
		return out
	}
	for _, tc := range []struct {
		name, src string
		want      []string
	}{
		{"module", `module m; localparam int W = 3; class C; localparam int W = W + 1; endclass endmodule`, nil},
		{"module parameter", `module m #(int W = 3); class C; localparam int W = W + 1; endclass endmodule`, nil},
		{"unit", `localparam int W = 3; class C; localparam int W = W + 1; endclass`, nil},
		{"import", `package p; localparam int W = 3; endpackage module m; import p::*; class C; localparam int W = W + 1; endclass endmodule`, nil},
		{"import of one name", `package p; localparam int W = 3; endpackage module m; import p::W; class C; localparam int W = W + 1; endclass endmodule`, nil},
		{"outer class", `class D; localparam int W = 3; class C; localparam int W = W + 1; endclass endclass`, nil},
		{"base class", `class B; localparam int W = 3; endclass class C extends B; localparam int W = W + 1; endclass`, nil},
		{"operand of a cast", `module m; localparam int W = 3; class C; localparam int W = int'(W) + $clog2(W); endclass endmodule`, nil},
		{"no other", `module m; class C; localparam int W = W + 1; endclass endmodule`, loop("W")},
		{"in the class by its scope", `module m; localparam int W = 3; class C; localparam int W = C::W + 1; endclass endmodule`, loop("W")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := specMessages(t, false, tc.src); !slices.Equal(got, tc.want) {
				t.Errorf("%s\ngot  %q\nwant %q", tc.src, got, tc.want)
			}
		})
	}
}

// The value of a localparam needs each operand that is always evaluated (LRM
// 11.3.5), however deep, but not what a type query names (LRM 20.6.2).
func TestLocalparamsThatNeedThemselves(t *testing.T) {
	for value, loops := range map[string]bool{
		`C#(i+1)::V`:                    true,
		`int'(C#(i+1)::V)`:              true,
		`{2{C#(i+1)::V}}`:               true,
		`{C#(i+1)::V{1'b1}}`:            true,
		`{C#(i+1)::V, 1'b0}`:            true,
		`C#(i+1)::V[3:0]`:               true,
		`P[C#(i+1)::V]`:                 true,
		`P[C#(i+1)::V +: 2]`:            true,
		`$clog2(C#(i+1)::V)`:            true,
		`f(C#(i+1)::V)`:                 true,
		`f(.a(C#(i+1)::V))`:             true,
		`C#(i+1)::V inside {1, 2}`:      true,
		`1 inside {[0:C#(i+1)::V]}`:     true,
		`C#(i+1)::V ? 1 : 2`:            true,
		`C#(i+1)::V && 1`:               true,
		`i ? C#(i+1)::V : 2`:            false,
		`i && C#(i+1)::V`:               false,
		`i || int'(C#(i+1)::V)`:         false,
		`i -> C#(i+1)::V`:               false,
		`$bits(C#(i+1)::V)`:             false,
		`$bits(int'(C#(i+1)::V))`:       false,
		`f(i ? $clog2(C#(i+1)::V) : 0)`: false,
	} {
		src := `class C #(int i = 0); localparam bit [7:0] P = 3; static function int f(int a); return a; endfunction localparam int V = ` + value + `; endclass module m; endmodule`
		var want []string
		if loops {
			want = []string{fmt.Sprintf(paramLoop, "V")}
		}
		if got := specMessages(t, false, src); !slices.Equal(got, want) {
			t.Errorf("%s\ngot  %q\nwant %q", src, got, want)
		}
	}
}

// A list of types may be of any length: each cell is another specialization of
// the class (LRM 8.25), whose width is found through all those below it.
func TestNestedTypeParametersOfOneClass(t *testing.T) {
	defer debug.SetMaxStack(debug.SetMaxStack(recursionStack))
	const classes = `class W #(int w = 1); typedef logic [w-1:0] A; endclass class Nil; logic [7:0] v; endclass
class Cons #(type Tl = Nil); static Tl t; typedef W#($bits(t.v) + 8)::A D; D v; endclass`
	for _, n := range []int{2, 5, 9, 100} {
		nested := strings.Repeat("Cons#(", n) + "Nil" + strings.Repeat(")", n)
		typedefs := "typedef Nil t0;"
		for i := range n {
			typedefs += fmt.Sprintf(" typedef Cons#(t%d) t%d;", i, i+1)
		}
		use := fmt.Sprintf(` c; if ($bits(c.v) != %d) $error("w"); endmodule`, 8*(n+1))
		use, want := proven(use)
		inEveryOrder(t, classes+" module m; "+nested+use, want)
		inEveryOrder(t, classes+" module m; "+typedefs+fmt.Sprintf(" t%d", n)+use, want)
	}
}

// probed is n classes, each made by class from its number and those of the two
// it names, and last. With span 1 both are the next one, with 2 the next two
// around a circle.
func probed(n int, class string, span int, last string) string {
	var b strings.Builder
	for k := range n + 1 {
		fmt.Fprintf(&b, "typedef class K%d; ", k)
	}
	for k := range n {
		x, y := k+1, k+1
		if span == 2 {
			x, y = (k+1)%n, (k+2)%n
		}
		fmt.Fprintf(&b, class, k, x, y)
	}
	return b.String() + last + "module m; endmodule"
}

// What cannot be worked out, or only by following a great many references, is
// given up in bounded time and memory, whichever way it grows.
func TestSpecializationWorkIsBounded(t *testing.T) {
	defer debug.SetMaxStack(debug.SetMaxStack(recursionStack))
	fn := func(params, body, use string) string {
		return `class C #(` + params + `); static function int f(); ` + body + ` endfunction localparam int F = f(); typedef logic [F-1:0] A; endclass module m; ` + use + ` endmodule`
	}
	tooDeep, byValue := []string{fmt.Sprintf(tooDeep, "A")}, loops("type A")
	for _, tc := range []struct {
		name, src string
		want      []string
	}{
		{"branches without end, by typedef", `class C #(int i = 0); typedef struct packed { C#(2*i)::S x; C#(2*i+1)::S y; } S; endclass module m; C#(1)::S s; endmodule`,
			[]string{fmt.Sprintf(memberLoop, "x", "S"), fmt.Sprintf(memberLoop, "y", "S")}},
		{"branches without end, by function", fn("int i = 1", "return $bits(C#(i+1)::A) + $bits(C#(i+2)::A);", "C#(1)::A s;"), tooDeep},
		// Doubled often enough, an int is 0, and stays so.
		{"branches that come to one value", fn("int i = 1", "return $bits(C#(2*i)::A) + $bits(C#(2*i+1)::A);", "C#(1)::A s;"), []string{fmt.Sprintf(valueLoop, "A")}},
		{"branches without end from one value", fn("int i = 0", "if (i <= 0) return 1; return $bits(C#(2*i)::A) + $bits(C#(2*i+1)::A);", "C#(1)::A s;"), tooDeep},
		{"branches 20 deep", fn("int i = 0", "if (i <= 0) return 1; return ($bits(C#(i-1)::A) + $bits(C#(i-1)::A)) % 1000 + 1;", "C#(20)::A s; if ($bits(s) != 151) $error(\"w\");"), nil},
		{"string four times as long", `class C #(string s = "ab"); typedef C#({s,s,s,s})::A A; endclass module m; C#("abc")::A x; endmodule`, byValue},
		{"string 64 times as long", `class C #(string s = "ab"); typedef C#({64{s}})::A A; endclass module m; C#("abc")::A x; endmodule`, byValue},
		{"string that grows in a function", fn(`string s = "ab"`, `if (s == "ab") return 1; return $bits(C#({s,s,s,s})::A);`, `C#("abc")::A x;`), tooDeep},
		{"string that a function makes", fn(`string s = "ab"`, `if (s == "ab") return 1; return $bits(C#(g(s))::A);`, `C#("abc")::A x;`), tooDeep},
		{"string that $sformatf makes", fn(`string s = "ab"`, `if (s == "ab") return 1; return $bits(C#($sformatf("%s%s", s, s))::A);`, `C#("abc")::A x;`), tooDeep},
		{"string that grows slowly", fn(`string s = "ab"`, `if (s == "ab") return 1; return $bits(C#({s, "`+strings.Repeat("x", 200)+`"})::A);`, `C#("abc")::A x;`), tooDeep},
		// The name check follows these by their text, defaults included.
		{"defaults that branch", probed(40, "class K%d #(int i = 0, int j = $bits(K%d#(i+1)::A) + $bits(K%d#(i+2)::A)); typedef logic [j:0] A; endclass ", 1, "class K40 #(int i = 0); typedef logic [$bits(K40#(i+1)::A):0] A; endclass "), loops("type A")},
		{"values that branch in a circle", probed(40, "class K%d #(int i = 0); localparam int V = K%d#(i+1)::V + K%d#(i+2)::V + $bits(A); typedef logic [V:0] A; endclass ", 2, "class K40; endclass "), []string{fmt.Sprintf(paramLoop, "V")}},
		{"types that branch", probed(22, "class K%d #(type T = int, type U = K%d#(T)::A, type V = K%d#(byte)::A); typedef struct { U x; V y; } A; endclass ", 1, "class K22 #(type T = int); typedef K22#(T)::A A; endclass "), loops("type A")},
		// Every handle names one more specialization to check the body of.
		{"handles without end to a member without end", strings.Replace(fn("int i = 0", "if (i == 0) return 1; return $bits(C#(i-1)::A) + 1;", "C#(3) x;"), "endclass", "C#(i-1) h; A v; endclass", 1), nil},
		{"handles without end to a longer way each", strings.Replace(fn("int i = 0", "if (i <= 0) return 1; return $bits(C#(i-1)::A) + 1;", "C#(3) x;"), "endclass", "C#(i+1) h; A v; endclass", 1), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if strings.Contains(tc.src, "g(s)") {
				tc.src = strings.Replace(tc.src, "static function int f", "static function string g(string t); return {t,t,t,t,t,t,t,t}; endfunction static function int f", 1)
			}
			if tc.want == nil {
				tc.src, tc.want = proven(tc.src)
			}
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			start := time.Now()
			if got := specMessages(t, false, tc.src); !slices.Equal(got, tc.want) {
				t.Errorf("%s\ngot  %q\nwant %q", tc.src, got, tc.want)
			}
			runtime.ReadMemStats(&after)
			// Far more than any takes, with the race detector on a slow
			// machine too, and far less than one that is not bounded.
			if d := time.Since(start); d > time.Minute {
				t.Errorf("took %v", d)
			}
			if n := after.TotalAlloc - before.TotalAlloc; n > 8<<30 {
				t.Errorf("allocated %d MB", n>>20)
			}
			t.Logf("%v, %d MB allocated", time.Since(start).Round(time.Millisecond), (after.TotalAlloc-before.TotalAlloc)>>20)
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
