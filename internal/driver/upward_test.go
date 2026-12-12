package driver

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Only the name check binds a clocking signal's expression, and elaboration,
// which checks the upward name in it (LRM 23.8), runs at the same time: the
// report must not depend on which of the two gets there first. The classes
// keep the name check busy long after elaboration would have finished.
func TestUpwardNameBoundOnlyByTheNameCheck(t *testing.T) {
	var src strings.Builder
	for i := range 500 {
		src.WriteString("class c" + strconv.Itoa(i) + "; rand int a, b; constraint x { a + b * 2 > a - b; b inside {[0:a]}; } endclass\n")
	}
	src.WriteString("interface i; logic clk; clocking cb @(posedge clk); input b = top.sig; endclocking endinterface\n")
	path := filepath.Join(t.TempDir(), "u.sv")
	if err := os.WriteFile(path, []byte(src.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	for range 20 {
		res, err := Analyze(context.Background(), Options{Files: []string{path}, Elaborate: true})
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, d := range res.Diagnostics {
			found = found || strings.Contains(d.Message, `"top.sig" is not declared`)
		}
		if !found {
			t.Fatalf("top.sig was not reported: %v", res.Diagnostics)
		}
	}
}
