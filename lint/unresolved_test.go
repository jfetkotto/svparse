package lint

import (
	"context"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/elab"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/sema"
)

// Every rule runs over a design holding black boxes, and a net driven only by
// one is not reported as undriven.
func TestUnresolvedInstances(t *testing.T) {
	src := `
module leaf (input logic i, output logic o);
  assign o = i;
endmodule
module top (input logic a, output logic y);
  logic n, m;
  cellx #(.W(3)) u (.A(a), .Z(n));
  cellx v [1:0] (n, m);
  leaf w (.i(m), .o(y));
  cellx x (.A(ext));
endmodule
`
	res := preprocessor.PreprocessDetailed("t.sv", src, nil, preprocessor.Options{KeepComments: true})
	file, errs := parser.Parse("t.sv", res.Tokens)
	if len(errs) != 0 {
		t.Fatalf("parse errors %+v", errs)
	}
	comp := sema.NewCompilation(sema.Options{})
	comp.AddFile(file)
	design, _ := elab.Elaborate(context.Background(), comp, elab.Options{KeepUnresolved: true})
	cfg := Config{Rules: map[string]string{}}
	for _, r := range Rules() {
		cfg.Rules[r.Name] = "warning"
	}
	for _, d := range Run(context.Background(), Input{Comp: comp, Design: design, Comments: res.Comments}, cfg) {
		t.Log(d)
		if strings.HasPrefix(d.Code, "undriven") || strings.HasPrefix(d.Code, "unused") || strings.HasPrefix(d.Code, "unconnected") {
			t.Errorf("unexpected: %v", d)
		}
	}
}
