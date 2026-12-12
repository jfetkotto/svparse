package elab

import (
	"os"
	"strings"
	"testing"
)

// A configuration built by a constant function with struct and array locals
// gates generate blocks (LRM 13.4.3, 27.5).
func TestConstantFunctionAggregates(t *testing.T) {
	src, err := os.ReadFile("testdata/constfunc_aggregates.sv")
	if err != nil {
		t.Fatal(err)
	}
	d := mustElab(t, string(src), Options{Tops: []string{"top"}})
	var names []string
	for _, c := range d.Tops[0].Children {
		names = append(names, c.Name)
	}
	if got := strings.Join(names, " "); got != "la_B la_C la_D" {
		t.Errorf("blocks: %s", got)
	}
}
