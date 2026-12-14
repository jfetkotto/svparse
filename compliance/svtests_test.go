package main

import (
	"os"
	"path/filepath"
	"testing"
)

// verdict runs src, with its header, as the sv-tests suite would.
func verdict(t *testing.T, header, src string, files map[string]string) []string {
	t.Helper()
	root := t.TempDir()
	for rel, text := range files {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(root, "sub", "a.sv")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	c := svCase("sv-tests/sub/a.sv", path, ParseMetadata(header), nil)
	return c.Judge(perform(&c.Job))
}

func TestSVTestsJudging(t *testing.T) {
	const garbage = "`ifndef FLAG\n  garbage ( {{\n`endif\nmodule m; endmodule\n"
	const procNet = "module top; wire w; initial w = 1; endmodule"
	const twoTops = "module top; endmodule module other; nosuch u(); endmodule"
	const includes = "module m;\n`include \"near.svh\"\n`include \"far.svh\"\nendmodule\n"
	headers := map[string]string{"sub/near.svh": "wire near;\n", "sub/inc/far.svh": "wire far;\n"}
	for _, tc := range []struct {
		name, header, src string
		want              string
	}{
		{"preprocessing only is not judged on the parser", ":type: preprocessing\n", "module ( ;;; endmodule\n", ""},
		{"a parse error", ":type: parsing\n", "module ( ;\n", vFalseReject},
		{"without the define", ":type: parsing\n", garbage, vFalseReject},
		{"defines reach the preprocessor", ":type: parsing\n:defines: FLAG\n", garbage, ""},
		{"incdirs", ":type: parsing\n:incdirs: inc\n", includes, ""},
		{"no incdirs", ":type: parsing\n", includes, vFalseReject},
		{"elaboration finds it", ":type: elaboration\n", procNet, vFalseReject},
		{"parsing does not elaborate", ":type: parsing\n", procNet, ""},
		{"simulation is judged on elaboration", ":type: simulation elaboration parsing\n", procNet, vFalseReject},
		{"a warning does not reject", ":type: elaboration\n", "module top; logic [15:0] a; leaf u(.d(a)); endmodule module leaf(input [7:0] d); endmodule", ""},
		{"the named top only", ":type: elaboration\n:top_module: top\n", twoTops, ""},
		{"every top", ":type: elaboration\n", twoTops, vFalseReject},
		{"only simulation can show it", ":should_fail_because: x\n:type: simulation\n", "module m; endmodule\n", ""},
		{"names elaboration, so judged", ":should_fail_because: x\n:type: simulation elaboration\n", "module m; endmodule\n", vFalseAccept},
		{"detected although deferred", ":should_fail_because: x\n:type: simulation\n", "module ( ;\n", ""},
	} {
		got := verdict(t, tc.header, tc.src, headers)
		if tc.want == "" && len(got) != 0 || tc.want != "" && (len(got) != 1 || got[0] != tc.want) {
			t.Errorf("%s: verdicts %q, want %q", tc.name, got, tc.want)
		}
	}
}
