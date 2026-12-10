package driver

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// checkSource runs the whole check over one file and returns its diagnostics
// as "severity code message" lines.
func checkSource(t *testing.T, src string) []string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "t.sv")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := Analyze(context.Background(), Options{Files: []string{path}, Elaborate: true})
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, d := range res.Diagnostics {
		sev := "error"
		if d.Severity == diag.Warning {
			sev = "warning"
		}
		out = append(out, sev+" "+d.Code+" "+d.Message)
	}
	return out
}

// Forms simulators accept and the LRM does not are warned of, not refused (LRM
// 6.20.2, 6.23).
func TestNonStandardForms(t *testing.T) {
	got := checkSource(t, `
interface ifx #(parameter int W = 1) (); endinterface
module top;
  ifx #(.W(5)) a ();
  ifx #(.W(5)) b [2] ();
  localparam int V = a.W;
  localparam int E = b[1].W;
  type(V) x;
  var type(V) y;
  initial for (type(V) i = 0; i < 1; i++) ;
endmodule`)
	warnings := 0
	for _, g := range got {
		if strings.HasPrefix(g, "warning non-standard") {
			warnings++
		} else {
			t.Error(g)
		}
	}
	if warnings != 4 {
		t.Errorf("want 4 warnings: %v", got)
	}
}

// Another instance's parameter is not a constant, and must be reported rather
// than read as the default without a word.
func TestHierarchicalParameterIsNotConstant(t *testing.T) {
	for name, src := range map[string]string{
		"module instance": "module s #(parameter int W = 3) (); endmodule module top; s #(.W(7)) u (); localparam int V = u.W; endmodule",
		"nested interface": `interface inner #(parameter int W = 1); endinterface
interface outer; inner #(.W(7)) i (); endinterface
module top; outer a (); localparam int V = a.i.W; endmodule`,
	} {
		got := checkSource(t, src)
		if !strings.Contains(strings.Join(got, "\n"), "hierarchical name is not a constant") {
			t.Errorf("%s: %v", name, got)
		}
	}
}
