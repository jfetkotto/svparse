package driver

import (
	"context"
	"testing"
)

// An output port of a nested element drives what is connected to it (LRM 23.3.3.2).
// The source alone tells of a conflict only if it is there for any parameters;
// elaboration tells of the rest, and each is reported once.
func TestDriversByNestedOutputPorts(t *testing.T) {
	for _, r := range []struct {
		name, src string
		want      int
	}{
		{"a loop of no iterations", "module top; logic v; module n(output logic o); assign o=1; endmodule for (genvar g=0; g<0; g++) begin n u(v); end assign v = 1; endmodule", 0},
		{"an overridden index", "module top #(int P=0); logic [3:0] v; module n(output logic o); assign o=1; endmodule n u(v[P]); assign v[0] = 1; endmodule module tb; top #(1) t(); endmodule", 0},
		{"directly", "module top; logic v; module n(output logic o); assign o=1; endmodule n u(v); assign v = 1; endmodule", 1},
		{"a loop of one", "module top; logic v; module n(output logic o); assign o=1; endmodule for (genvar g=0; g<1; g++) begin n u(v); end assign v = 1; endmodule", 1},
		{"other loop of none", "module top; logic v; module n(output logic o); assign o=1; endmodule n u(v); for (genvar g=0; g<0; g++) assign v = 1; endmodule", 0},
		{"other loop of one", "module top; logic v; module n(output logic o); assign o=1; endmodule n u(v); for (genvar g=0; g<1; g++) assign v = 1; endmodule", 1},
		{"other if (1)", "module top; logic v; module n(output logic o); assign o=1; endmodule n u(v); if (1) assign v = 1; endmodule", 1},
		{"other if (0)", "module top; logic v; module n(output logic o); assign o=1; endmodule n u(v); if (0) assign v = 1; endmodule", 0},
		{"same if (0)", "module top; logic v; module n(output logic o); assign o=1; endmodule if (0) begin n u(v); assign v = 1; end endmodule", 0},
		{"same if (1)", "module top; logic v; module n(output logic o); assign o=1; endmodule if (1) begin n u(v); assign v = 1; end endmodule", 1},
		{"own block if (0)", "module top; module n(output logic o); assign o=1; endmodule if (0) begin logic v; n u(v); assign v = 1; end endmodule", 0},
		{"own block if (1)", "module top; module n(output logic o); assign o=1; endmodule if (1) begin logic v; n u(v); assign v = 1; end endmodule", 1},
		{"index other", "module top #(int P=0); logic [3:0] v; module n(output logic o); assign o=1; endmodule n u(v[0]); assign v[P] = 1; endmodule module tb; top #(1) t(); endmodule", 0},
		{"index fixed", "module top #(int P=0); logic [3:0] v; module n(output logic o); assign o=1; endmodule n u(v[0]); assign v[0] = 1; endmodule module tb; top #(1) t(); endmodule", 1},
		{"index local", "module top; localparam P=0; logic [3:0] v; module n(output logic o); assign o=1; endmodule n u(v[P]); assign v[0] = 1; endmodule", 1},
		{"index whole", "module top #(int P=0); logic [3:0] v; module n(output logic o); assign o=1; endmodule n u(v[P]); assign v = 1; endmodule module tb; top #(1) t(); endmodule", 1},
		{"two ports", "module top; logic v; module n(output logic o); assign o=1; endmodule n u(v); n w(v); endmodule", 1},
		{"two ports named", "module top; logic v; module n(output logic o); assign o=1; endmodule n u(.o(v)); n w(.o(v)); endmodule", 1},
		{"by a wildcard", "module top; logic o; module n(output logic o); assign o=1; endmodule n u(.*); assign o = 1; endmodule", 1},
		{"wild loop of none", "module top; logic o; module n(output logic o); assign o=1; endmodule for (genvar g=0; g<0; g++) n u(.*); assign o = 1; endmodule", 0},
		{"in no instance", "module top; module m(input a); logic v; module n(output logic o); assign o=1; endmodule n u(v); assign v = 1; endmodule endmodule", 1},
		{"in no instance if", "module top; module m(input a); logic v; module n(output logic o); assign o=1; endmodule if (0) n u(v); assign v = 1; endmodule endmodule", 0},
		{"outer variable", "module top; logic v; module n(output logic o); assign o=1; endmodule module m; n u(v); endmodule assign v = 1; endmodule", 1},
		{"outer variable of no instance", "module top; logic v; module n(output logic o); assign o=1; endmodule module m(input a); n u(v); endmodule assign v = 1; endmodule", 0},
		{"between two others", "module top; logic v; module n(output logic o); assign o=1; endmodule assign v=1; n u(v); assign v = 1; endmodule", 2},
		{"in a loop of no iterations, between two others", "module top; logic v; module n(output logic o); assign o=1; endmodule assign v=1;\nfor (genvar g=0; g<0; g++) n u(v);\nassign v = 1; endmodule", 1},
		{"always", "module top; logic v; module n(output logic o); assign o=1; endmodule n u(v); initial v = 1; endmodule", 1},
		{"extern ordered loop of none", "extern module n(output logic o); module n(.*); assign o=1; endmodule module top; logic v; for (genvar g=0; g<0; g++) begin n u(v); end assign v = 1; endmodule", 0},
		{"extern ordered", "extern module n(output logic o); module n(.*); assign o=1; endmodule module top; logic v; n u(v); assign v = 1; endmodule", 1},
		{"extern wild loop of none", "extern module n(output logic v); module n(.*); assign v=1; endmodule module top; logic v; for (genvar g=0; g<0; g++) begin n u(.*); end assign v = 1; endmodule", 0},
		{"after a null port, in a loop of no iterations", "module n(, o); output logic o; assign o=1; endmodule module top; logic v; for (genvar g=0; g<0; g++) begin n u(,v); end assign v = 1; endmodule", 0},
		{"after a null port", "module n(, o); output logic o; assign o=1; endmodule module top; logic v; n u(,v); assign v = 1; endmodule", 1},
		{"a non-ANSI port", "module top; logic v; module n(o); output logic o; assign o=1; endmodule for (genvar g=0; g<1; g++) n u(v); assign v = 1; endmodule", 1},
		{"unit", "logic v; module top; module n(output logic o); assign o=1; endmodule n u(v); endmodule module b; assign v = 1; endmodule", 1},
		{"uwire", "module top; uwire v; module n(output logic o); assign o=1; endmodule n u(v); assign v = 1; endmodule", 1},
		{"defparam", "module top; parameter P=0; logic [3:0] v; module n(output logic o); assign o=1; endmodule n u(v[P]); assign v[0] = 1; endmodule module tb; top t(); defparam t.P=1; endmodule", 0},
	} {
		res, err := Analyze(context.Background(), Options{Files: []string{write(t, t.TempDir(), "a.sv", r.src)}, Elaborate: true})
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Diagnostics) != r.want {
			t.Errorf("%s: %d errors, want %d\n%v", r.name, len(res.Diagnostics), r.want, res.Diagnostics)
		}
	}
}
