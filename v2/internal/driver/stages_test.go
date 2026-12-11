package driver

import (
	"context"
	"reflect"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/elab"
	"github.com/jfetkotto/svparse/v2/sema"
)

// Analyze runs the statement and name checks and elaboration at once. Each
// must find what it reports by looking itself (AGENTS.md), so the result is
// the same as running them one after another, whichever fills a shared cache
// entry first; the source has findings all three could reach through the
// same parameters, types and names.
func TestAnalyzeStagesMatchOneByOne(t *testing.T) {
	dir := t.TempDir()
	a := write(t, dir, "a.sv", `package p;
  parameter int BAD = nosuch_fn(1);
  typedef logic [BAD-1:0] bad_t;
  typedef struct packed { logic [3:0] f; } s_t;
endpackage
module top #(parameter int W = p::BAD);
  import p::*;
  logic c;
  logic [7:0] x;
  bad_t b;
  s_t s;
  always_ff @(posedge c) x[0] <= 1;
  always_ff @(posedge c) x[0] <= 0;
  initial y = 1;
  logic y;
  assign s.g = 1;
  child #(.N(W)) u(.i(x), .o());
  missing m();
  wire [3:0] n = x;
endmodule
module child #(parameter int N = 1) (input logic [N-1:0] i, output logic o);
  assign o = i[N+3];
  assign o = 1'b0;
endmodule
`)
	b := write(t, dir, "b.sv", `class base; endclass
class other; endclass
module top2;
  base bb;
  other oo;
  initial bb = oo;
  int q = undeclared_name;
endmodule
`)
	files := []string{a, b}
	var want []diag.Diagnostic
	{
		res, err := Analyze(context.Background(), Options{Files: files, Elaborate: true})
		if err != nil {
			t.Fatal(err)
		}
		comp := sema.NewCompilation(sema.Options{})
		for _, f := range res.Files {
			comp.AddFile(f)
		}
		var set diag.Set
		set.AddAll(comp.Diagnostics())
		m := comp.Model()
		set.AddAll(m.Diagnostics())
		set.AddAll(m.CheckStatements())
		set.AddAll(m.CheckNames())
		_, ds := elab.Elaborate(context.Background(), comp, elab.Options{CheckAssignments: true})
		set.AddAll(ds)
		want = set.Sorted()
	}
	if len(want) < 8 {
		t.Fatalf("the source should give findings from every stage, got %v", want)
	}
	t.Logf("%d findings: %s", len(want), codes(want))
	for i := 0; i < 20; i++ {
		res, err := Analyze(context.Background(), Options{Files: files, Elaborate: true})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(res.Diagnostics, want) {
			t.Fatalf("run %d: concurrent stages gave\n%v\none by one\n%v", i, res.Diagnostics, want)
		}
	}
}
