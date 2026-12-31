package elab

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// A method's local parameter must be constant even if it is never read
// (LRM 6.20.4). Its initializer belongs to the specialization (LRM 8.25).
func TestMethodLocalParameter(t *testing.T) {
	const src = `module top;
  typedef logic dyn_t[];
  class C #(type T = dyn_t);
    logic [4:0] prop;
    static logic [4:0] shared;
    extern function int f();
    task t();
      begin : blk
        localparam int N = $random();
      end
    endtask
  endclass
  function int C::f();
    localparam int M = $size(this.prop);
    localparam int S = $size(shared);
    T data;
    localparam int P = $size(data);
    return M+S+P;
  endfunction
  C #(logic [6:0]) obj;
  initial begin obj = new(); obj.t(); $display("%d", obj.f()); end
endmodule`
	_, ds := elaborate(t, src, Options{Tops: []string{"top"}, CheckAssignments: true})
	if len(ds) != 2 {
		t.Fatalf("want two nonconstant initializers, got %v", ds)
	}
	want := map[int]string{9: "11.2.1", 14: "20.7"}
	for _, d := range ds {
		line := d.Range.Line + 1
		if d.Code != diag.CodeNotConstant || want[line] != d.Clause {
			t.Errorf("unexpected diagnostic: %v", d)
		}
		delete(want, line)
	}
}

// A call alone can name a specialization (LRM 8.10, 8.25).
func TestStaticMethodLocalParameter(t *testing.T) {
	const src = `class C #(int W=0);
  static function int f(int a);
    localparam int N = a + W;
    return 1;
  endfunction
endclass
module top;
  initial $display("%d", C#(4)::f(3));
endmodule`
	_, ds := elaborate(t, src, Options{Tops: []string{"top"}, CheckAssignments: true})
	if len(ds) != 1 || ds[0].Code != diag.CodeNotConstant || ds[0].Range.Line != 2 {
		t.Fatalf("want one nonconstant parameter, got %v", ds)
	}
}

// The lexical binder cannot follow all members of a type parameter or of
// a base class supplied by one (LRM 8.13, 8.25). A localparam can reach such
// a name through another parameter's initializer.
func TestMethodParameterThroughTypeParameter(t *testing.T) {
	const src = `class pkt;
  localparam int WIDTH=8;
  typedef int t;
  static function int width(); return 8; endfunction
endclass
class driver #(type T=pkt);
  localparam int CL=T::WIDTH;
  function int bytes();
    localparam int N=T::WIDTH/8;
    typedef T::t alias_t;
    localparam alias_t A=42;
    localparam int M=CL;
    localparam int D=T::width();
    return N+M+D;
  endfunction
endclass
class driver2 #(type T=pkt) extends T;
  function int bytes();
    localparam int N=WIDTH/8;
    localparam t A=42;
    localparam int M=width();
    return N+A+M;
  endfunction
endclass
module top; driver #(pkt) d; driver2 #(pkt) d2; endmodule`
	_, ds := elaborate(t, src, Options{Tops: []string{"top"}, CheckAssignments: true})
	if len(ds) != 0 {
		t.Fatalf("unexpected diagnostics: %v", ds)
	}
}

func TestMethodParameterUnresolvedNames(t *testing.T) {
	const src = `class C;
  function int f(int a);
    localparam int X=missing;
    localparam int Y=unknown();
    localparam int Z=a;
    return X+Y+Z;
  endfunction
endclass
module top; C c; endmodule`
	_, ds := elaborate(t, src, Options{Tops: []string{"top"}, CheckAssignments: true})
	if len(ds) != 3 || ds[0].Code != diag.CodeUndeclared || ds[1].Code != diag.CodeUndeclared || ds[2].Code != diag.CodeNotConstant {
		t.Fatalf("want one error per initializer, got %v", ds)
	}
}

func TestMethodParameterCycle(t *testing.T) {
	const src = `class C #(int W=0);
  localparam int A=A;
  function int f();
    localparam int N=A;
    localparam int R=$random();
    return 1;
  endfunction
endclass
module top; C#(1) c; endmodule`
	_, ds := elaborate(t, src, Options{Tops: []string{"top"}, CheckAssignments: true})
	if len(ds) != 2 || ds[0].Code != diag.CodeCircularParameter || ds[1].Code != diag.CodeNotConstant {
		t.Fatalf("want a cycle and a nonconstant initializer, got %v", ds)
	}
}

func TestMethodParameterWithUnknownBase(t *testing.T) {
	const src = `class pkt;
  typedef int t;
  localparam int WIDTH=8;
endclass
class C #(type T=pkt) extends T;
  function int f();
    typedef T::t alias_t;
    localparam alias_t N=$random();
    localparam int M=WIDTH+$random();
    return 1;
  endfunction
endclass
module top; C#(pkt) c; endmodule`
	_, ds := elaborate(t, src, Options{Tops: []string{"top"}, CheckAssignments: true})
	if len(ds) != 2 || ds[0].Code != diag.CodeNotConstant || ds[1].Code != diag.CodeNotConstant {
		t.Fatalf("want both nonconstant calls, got %v", ds)
	}
}

// LRM 8.23 permits a typedef through T, but not a direct use of T::t
// as a local parameter's declaration type.
func TestMethodParameterDirectTypeSelection(t *testing.T) {
	const src = `class pkt; typedef int t; endclass
class C #(type T=pkt);
  function int f();
    localparam T::t N=1;
    return N;
  endfunction
endclass
module top; C#(pkt) c; endmodule`
	_, ds := elaborate(t, src, Options{Tops: []string{"top"}, CheckAssignments: true})
	if len(ds) != 1 || ds[0].Code != diag.CodeUndeclared || ds[0].Range.Line != 3 {
		t.Fatalf("want one invalid type selection, got %v", ds)
	}
}

// A dependent alias is checked against the actual type, even if the class
// default would have supplied its member (LRM 8.23, 8.25).
func TestMethodParameterBadAlias(t *testing.T) {
	for _, arg := range []string{"int", "missing", "value_only"} {
		src := `class pkt; typedef int t; endclass
class missing; endclass
class value_only; static int t; endclass
class C #(type T = pkt);
  typedef T::t alias_t;
  function int f();
    localparam alias_t N = 4;
    return N;
  endfunction
endclass
module top; C#(` + arg + `) obj; endmodule`
		_, ds := elaborate(t, src, Options{Tops: []string{"top"}, CheckAssignments: true})
		if len(ds) != 1 || ds[0].Code != diag.CodeInvalidType || ds[0].Clause != "8.23" {
			t.Errorf("C#(%s): want one invalid alias, got %v", arg, ds)
		}
	}
}
