package lint

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jfetkotto/svparse/v2/elab"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/sema"
)

// deepTypes declares, in a package, chains of forty structs and unions, packed
// and not, each made of two members of the one before ("typedef struct { t39 a;
// t39 b; } t40;"), and uses them in the ways that walk a type: $bits, casts,
// bit-stream casts and streams, equality, assignment, type parameters of
// modules and classes, constants, conversions between named packed types
// declared apart (s40 differs from r40 only in its last member's name). A
// walk that follows every path through such a type takes 2^40 steps.
func deepTypes(n int) string {
	var sb strings.Builder
	sb.WriteString(`module c #(type T = int, parameter T P = T'(0)) (input T i, output T o);
  assign o = i;
endmodule
class K #(type T = int);
  T x;
  function T get(); return x; endfunction
endclass
package p;
  typedef struct { bit a; bit b; } t1;
  typedef struct packed { bit a; bit b; } q1;
  typedef union { bit a; bit b; } u1;
  typedef union packed { bit a; bit b; } r1;
  typedef union packed { bit a; bit b; } s1;
`)
	for i := 2; i <= n; i++ {
		last := "b"
		if i == n {
			last = "z"
		}
		fmt.Fprintf(&sb, "  typedef struct { t%[1]d a; t%[1]d b; } t%[2]d;\n", i-1, i)
		fmt.Fprintf(&sb, "  typedef struct packed { q%[1]d a; q%[1]d b; } q%[2]d;\n", i-1, i)
		fmt.Fprintf(&sb, "  typedef union { u%[1]d a; u%[1]d b; } u%[2]d;\n", i-1, i)
		fmt.Fprintf(&sb, "  typedef union packed { r%[1]d a; r%[1]d b; } r%[2]d;\n", i-1, i)
		fmt.Fprintf(&sb, "  typedef union packed { s%[1]d a; s%[1]d %[3]s; } s%[2]d;\n", i-1, i, last)
	}
	sb.WriteString(`endpackage
module top(output int o, output logic [63:0] w);
  import p::*;
  t40 v, x;
  t16 s16;
  q16 a16;
  q15 b15;
  u40 un, un2;
  r40 rn;
  s40 sn;
  q40 qn;
  typedef bit [63:0] w_t;
  K #(t40) k;
  logic [7:0] bytes [];
  function automatic int f(t40 arg); return $bits(arg); endfunction
  c #(.T(t40)) ci (.i(v), .o(x));
  c #(.T(q16)) cq (.i(a16), .o());
  always_comb begin
    v = x;
    v.a = v.b;
    un = un2;
    a16 = q16'(b15);
    a16 = a16 + 1;
    a16 = {b15, b15};
    rn = sn;
    qn = qn;
    s16 = t16'(s16);
    w = w_t'(v);
    w = w_t'(un);
    w = w_t'(s16);
    o = (v == x) ? $bits(t40) : $bits(un);
    o = f(v) + $bits(v) + $bits(rn) + $bits(qn) + $bits(a16) + $size(v.a.a);
    bytes = {>>{s16}};
    s16 = {>>{bytes}};
    if (v inside {x}) o = 1;
    k = new;
    v = k.get();
  end
  localparam t40 LP = '{default: 0};
  localparam t16 LP16 = '{default: 0};
  localparam q16 LQ16 = '0;
  localparam int LB = $bits(LP16) + $bits(LQ16) + $bits(t40) + LQ16.a.a.a;
  initial $display(LP.a.a.a, LB, LP16 == LP16, LQ16 == LQ16, t16'(LQ16), $bits(t40));
endmodule
`)
	return strings.ReplaceAll(sb.String(), "40", fmt.Sprint(n))
}

// Every walk over the parts of a type is linear in the types it meets, not in
// the paths through them: the front end, elaboration with its checks, the
// model's checks and every lint rule finish on deepTypes(40) at once.
func TestDeeplySharedTypesStayLinear(t *testing.T) {
	src := deepTypes(40)
	done := make(chan struct{})
	go func() {
		defer close(done)
		res := preprocessor.PreprocessDetailed("t.sv", src, nil, preprocessor.Options{KeepComments: true})
		file, errs := parser.Parse("t.sv", res.Tokens)
		if len(errs) != 0 {
			t.Errorf("parse errors %+v", errs)
			return
		}
		comp := sema.NewCompilation(sema.Options{})
		comp.AddFile(file)
		m := comp.Model()
		m.CheckNames()
		m.CheckStatements()
		design, _ := elab.Elaborate(context.Background(), comp, elab.Options{CheckAssignments: true})
		Run(context.Background(), Input{Comp: comp, Design: design, Comments: res.Comments}, Config{})
	}()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("still walking deepTypes(40) after 20 s")
	}
}
