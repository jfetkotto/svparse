package elab

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// TestElabTasks reports the elaboration system tasks of the scopes that are
// elaborated (LRM 20.10.1): $fatal and $error as errors, $warning as a warning,
// $info not at all, and nothing from a generate branch no instance takes.
func TestElabTasks(t *testing.T) {
	src := `
module leaf #(parameter int W = 8);
  if (W < 4) begin : g
    $error("W is under 4");
  end
  if (W > 64) $fatal(1, "never");
  $warning("leaf built");
  $info("quiet");
endmodule
module top;
  leaf #(.W(2)) u_s ();
  leaf #(.W(8)) u_f ();
endmodule`
	_, ds := elaborate(t, src, Options{Tops: []string{"top"}})
	var got []string
	for _, d := range ds {
		if d.Code == diag.CodeElaborationTask {
			got = append(got, d.Severity.String()+" "+d.Message)
		}
	}
	want := []string{"error $error: W is under 4", "warning $warning: leaf built"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("got %q, want %q", got, want)
	}
}
