package driver

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A name in the compilation-unit scope is seen by what comes after it, not
// before; tasks and functions are the exception (LRM 3.12.1).
func TestCompilationUnitOrder(t *testing.T) {
	const pkg = "package p; typedef logic [3:0] nib_t; localparam int N = 4; endpackage\n"
	for name, tc := range map[string]struct {
		src  string
		fail bool
	}{
		"import before":      {"import p::*;\nmodule m #(parameter nib_t X = 0) (); endmodule", false},
		"import after":       {"module m #(parameter nib_t X = 0) (); endmodule\nimport p::*;", true},
		"named after":        {"module m; localparam int V = N; endmodule\nimport p::N;", true},
		"typedef before":     {"typedef int t;\nmodule m; t v; endmodule", false},
		"typedef after":      {"module m; t v; endmodule\ntypedef int t;", true},
		"parameter after":    {"module m; localparam int V = K; endmodule\nparameter int K = 1;", true},
		"variable in task":   {"task t; int x; x = 5 + b; endtask\nbit b;\nmodule m; endmodule", true},
		"function after":     {"module m; initial $display(f(1)); endmodule\nfunction int f(int a); return a; endfunction", false},
		"class itself":       {"class c; c next; endclass\nmodule m; c h; endmodule", false},
		"forward class":      {"typedef class c;\nmodule m; c h; endmodule\nclass c; endclass", false},
		"package unaffected": {"module m; p::nib_t v; endmodule", false},
	} {
		got := checkSource(t, pkg+tc.src)
		if failed := len(got) > 0; failed != tc.fail {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// With the files one unit, the order of the files is the order of the unit.
func TestCompilationUnitOrderAcrossFiles(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	p := write("p.sv", "package p; typedef logic [3:0] nib_t; endpackage\n")
	use := write("use.sv", "module m #(parameter nib_t X = 0) (); endmodule\n")
	imp := write("imp.sv", "import p::*;\n")
	for _, tc := range []struct {
		files []string
		fail  bool
	}{
		{[]string{p, imp, use}, false},
		{[]string{p, use, imp}, true},
	} {
		res, err := Analyze(context.Background(), Options{Files: tc.files, SingleUnit: true, Elaborate: true})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, d := range res.Diagnostics {
			got = append(got, d.Message)
		}
		if failed := strings.Contains(strings.Join(got, " "), "nib_t"); failed != tc.fail {
			t.Errorf("%v: %v", tc.files, got)
		}
	}
}
