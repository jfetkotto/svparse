package elab

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// The nearest declaration wins and each extends clause passes its own
// arguments to the base (LRM 8.13, 8.23, 8.25, 20.6.2).
func TestBitsOfClassAliasMember(t *testing.T) {
	const src = `class B #(int N=2); typedef bit [N-1:0] vec; endclass
class M #(int K=3) extends B#(K); endclass
class C extends M#(5); endclass
class S extends C; typedef logic [10:0] vec; endclass
typedef B#(17) Wide;
class D #(type T=C); typedef T::vec V; endclass
module top;
  D#()::V a;
  D#(.T(S))::V b;
  D#(Wide)::V c;
  localparam int A=$bits(a), BITS=$bits(b), W=$bits(c);
  if (A==5 && BITS==11 && W==17 && $bits(D#(C)::V)==5) begin:correct wire q; end
endmodule`
	d := mustElab(t, src, Options{Tops: []string{"top"}, CheckAssignments: true})
	if got := tree(d); got != "top : top\n  correct\n" {
		t.Fatal(got)
	}
}

// A nested class can see local typedefs and a subclass can see protected
// ones through a class type parameter (LRM 8.18, 8.23).
func TestAliasMemberVisible(t *testing.T) {
	const src = `class B;
  local typedef byte hidden;
  protected typedef int vec;
  class Inner #(type T=B); typedef T::hidden V; endclass
endclass
class C #(type T=B) extends B; typedef T::vec V; endclass
module top;
  B::Inner#(B)::V a;
  C#()::V b;
  if ($bits(a)==8 && $bits(b)==32) begin:correct wire q; end
endmodule`
	d := mustElab(t, src, Options{Tops: []string{"top"}, CheckAssignments: true})
	if got := tree(d); got != "top : top\n  correct\n" {
		t.Fatal(got)
	}
}

func TestAliasMemberInvalid(t *testing.T) {
	for _, test := range []struct {
		name, src string
		code      string
	}{
		{"local", `class B; local typedef int vec; endclass
class C #(type T=B) extends B; typedef T::vec V; endclass
module top; C#(B)::V v; endmodule`, diag.CodeClassRule},
		{"module", `class B; protected typedef int vec; endclass
module top #(type T=B); typedef T::vec V; V v; endmodule`, diag.CodeClassRule},
		{"packedUnpacked", `class A; typedef bit word[9]; endclass
class B extends A; endclass
class C #(type P=B); typedef P::word [1:0] V; endclass
module top; C#()::V x; endmodule`, diag.CodeInvalidType},
		{"cycle", `typedef class C;
class D #(type T=C); typedef T::vec vec; endclass
class C extends D#(C); endclass
module top; D#(C)::vec v; localparam int W=$bits(v); endmodule`, diag.CodeInvalidType},
		{"nestedMissing", `class A #(int N=3);
  class C #(type P=A#(N)); typedef P::missing V; endclass
endclass
module top; A#(9)::C#()::V x; endmodule`, diag.CodeInvalidType},
		{"nestedCycle", `class A #(int N=3);
  class C #(type P=A#(N)); typedef C#()::V V; endclass
endclass
module top; A#(9)::C#()::V x; endmodule`, diag.CodeInvalidType},
		{"dynamic", `class C; typedef int vec[]; endclass
class D #(type T=C); typedef T::vec V; endclass
module top; D#(C)::V v; localparam int W=$bits(v); endmodule`, diag.CodeNotConstant},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, ds := elaborate(t, test.src, Options{Tops: []string{"top"}, CheckAssignments: true})
			if len(ds) != 1 || ds[0].Code != test.code {
				t.Fatalf("want %v, got %v", test.code, ds)
			}
		})
	}
}

// Each outer specialization supplies its own defaults to the nested
// class. An explicit argument replaces only that default (LRM 8.25.1).
func TestBitsOfNestedClassDefault(t *testing.T) {
	const src = `class A #(type T=byte);
  class C #(type P=T); typedef P V; endclass
endclass
module top;
  A#(int)::C#()::V a;
  A#(logic [20:0])::C#()::V b;
  A#(int)::C#(shortint)::V c;
  A#()::C#()::V d;
  A#(int)::C#()::V again;
  if ($bits(a)==32 && $bits(b)==21 && $bits(c)==16 &&
      $bits(d)==8 && $bits(again)==32) begin:correct wire q; end
endmodule`
	d := mustElab(t, src, Options{Tops: []string{"top"}, CheckAssignments: true})
	if got := tree(d); got != "top : top\n  correct\n" {
		t.Fatal(got)
	}
}

// Reading a static variable cannot give a specialization a constant width
// (LRM 11.2.1). An override or a query of its type can.
func TestNestedClassDefaultWidth(t *testing.T) {
	const src = `class A #(int N=3);
  static int z=5;
  class C #(int M=z); typedef bit [M:1] V; endclass
  class D #(int M=$bits(z)); typedef bit [M:1] V; endclass
endclass
module top;
  A#(9)::C#()::V x;
  A#(9)::C#(5)::V y;
  A#(9)::D#()::V q;
  localparam int SIZE=$bits(x);
  if (SIZE==5) begin:wrong wire a; end
  if ($bits(y)==5 && $bits(q)==32) begin:correct wire b; end
endmodule`
	d, ds := elaborate(t, src, Options{Tops: []string{"top"}, CheckAssignments: true})
	if got := tree(d); got != "top : top\n  correct\n" || len(ds) == 0 {
		t.Fatalf("%s%v", got, ds)
	}
}

// A localparam cannot turn a static property into a constant, but it can
// hold a fixed width or the result of a constant function (LRM 6.20.4,
// 11.2.1, 20.6.2).
func TestNestedClassDefaultThroughLocalparam(t *testing.T) {
	const prefix = `class A #(int N=3);
  static int z=5;
  static function int f(); return 5; endfunction
  localparam K=`
	const suffix = `;
  localparam J=K;
  class C #(int M=J); typedef bit [M:1] V; endclass
endclass
module top;
  A#(9)::C#()::V x;
  localparam int SIZE=$bits(x);
  if (SIZE==5) begin:five wire a; end
  if (SIZE==32) begin:width wire b; end
  if (SIZE==9) begin:nine wire c; end
endmodule`
	for _, tc := range []struct{ expr, block string }{
		{"z", ""}, {"K", ""}, {"f()", "five"}, {"$bits(z)", "width"}, {"N", "nine"},
	} {
		d, ds := elaborate(t, prefix+tc.expr+suffix, Options{Tops: []string{"top"}, CheckAssignments: true})
		want := "top : top\n"
		if tc.block != "" {
			want += "  " + tc.block + "\n"
		}
		if tree(d) != want || (len(ds) == 0) != (tc.block != "") {
			t.Errorf("%s: got %s%v", tc.expr, tree(d), ds)
		}
	}
}

// The restriction on nonlocal variables follows calls made for a class
// parameter, including calls through localparams (LRM 13.4.3).
func TestNestedDefaultMethod(t *testing.T) {
	const prefix = `class A #(int N=3);
  static int z=5;
  static function int g(); return z; endfunction
  static function int f(); return g(); endfunction
  static function int size(); return $bits(z); endfunction
  static function int width(); return N; endfunction
  static function int shadow(); int z=4; return z; endfunction
`
	const suffix = `); typedef bit [M:1] V; endclass
endclass
module top;
  A#(9)::C#(`
	for _, tc := range []struct{ expr, arg, width string }{
		{"g()", "", ""}, {"f()", ".M()", ""}, {"K", "", ""},
		{"f()", "7", "7"}, {"size()", "", "32"}, {"width()", "", "9"}, {"shadow()", "", "4"},
	} {
		width := tc.width
		if width == "" {
			width = "5"
		}
		via := ""
		if tc.expr == "K" {
			via = "localparam int K=f(); "
		}
		src := prefix + via + "class C #(int M=" + tc.expr + suffix + tc.arg + `)::V x;
  localparam int SIZE=$bits(x);
  if (SIZE==` + width + `) begin:matched wire v; end
endmodule`
		d, ds := elaborate(t, src, Options{Tops: []string{"top"}, CheckAssignments: true})
		if tc.width == "" {
			if tree(d) != "top : top\n" || len(ds) != 1 || ds[0].Code != diag.CodeNotConstant || ds[0].Clause != "13.4.3" {
				t.Errorf("%v: %s%v", tc, tree(d), ds)
			}
		} else if tree(d) != "top : top\n  matched\n" || len(ds) != 0 {
			t.Errorf("%v: %s%v", tc, tree(d), ds)
		}
	}
}
