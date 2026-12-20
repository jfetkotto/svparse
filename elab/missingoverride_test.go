package elab

import (
	"fmt"
	"slices"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// missingOverrides lists, as "line:col name", the instances reported for
// giving no value to a parameter with no default (LRM 6.20.1).
func missingOverrides(ds []diag.Diagnostic) []string {
	var out []string
	for _, d := range ds {
		if d.Clause == "6.20.1" && d.Code == diag.CodeNotConstant && d.Range.Line >= 0 {
			var name, param string
			if _, err := fmt.Sscanf(d.Message, "instance %q gives no value to parameter %q", &name, &param); err == nil {
				out = append(out, fmt.Sprintf("%d:%d %s", d.Range.Line+1, d.Range.Character+1, name))
			}
		}
	}
	slices.Sort(out)
	return out
}

// TestMissingOverrideAtEveryInstantiation requires every instantiation that
// gives no value to a parameter with no default to be reported (LRM 6.20.1:
// "an overriding parameter value shall be specified in every instantiation"),
// whether its body is built or copied from another instance's (share.go). An
// instance array or an instantiation in a generate loop is one instantiation,
// reported once, as slang does.
func TestMissingOverrideAtEveryInstantiation(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want []string
	}{
		{"two instances", `module m #(parameter int W) (); endmodule
module top; m u1(); m u2(); endmodule`, []string{"2:15 u1", "2:23 u2"}},
		{"type parameter, one statement", `module m #(parameter type T) (); T x; endmodule
module top; m u1(), u2(); m #(.T(int)) u3(); endmodule`, []string{"2:15 u1", "2:21 u2"}},
		{"different parameters missing", `module m #(parameter int W, parameter int V) (); endmodule
module top; m #(.W(1)) u1(); m #(.W(1)) u2(); m #(.V(1)) u3(); m #(.V(1)) u4(); endmodule`, []string{"2:24 u1", "2:41 u2", "2:58 u3", "2:75 u4"}},
		{"instance array", `module m #(parameter int W) (); endmodule
module top; m u [1:0] (); m v [2] (); endmodule`, []string{"2:15 u", "2:29 v"}},
		{"generate loop", `module m #(parameter int W) (); endmodule
module top; for (genvar i = 0; i < 3; i++) begin : g m u(); m v [1:0] (); end m w(); endmodule`, []string{"2:56 u", "2:63 v", "2:81 w"}},
		{"inside a shared body", `module m #(parameter int W) (); endmodule
module mid; m u(); m v(); endmodule
module top; mid a(); mid b(); endmodule`, []string{"2:15 u", "2:22 v"}},
		{"with ports", `module m #(parameter int W) (input logic [W-1:0] a); endmodule
module top; logic [3:0] s; m u1(.a(s)); m u2(.a(s)); endmodule`, []string{"2:30 u1", "2:43 u2"}},
	}
	for _, c := range cases {
		for _, disable := range []bool{true, false} {
			for _, check := range []bool{false, true} {
				_, ds := elaborateLenient(c.name, c.src, Options{DisableSharing: disable, CheckAssignments: check})
				if got := missingOverrides(ds); !slices.Equal(got, c.want) {
					t.Errorf("%s (DisableSharing=%v, CheckAssignments=%v): reported %q, want %q", c.name, disable, check, got, c.want)
				}
			}
		}
		compareSharing(t, c.name, c.src, Options{})
	}
}

// TestMissingOverrideAfterAnEdit elaborates again after edits, taking what the
// last elaboration found, and requires each instantiation without a value for
// a parameter with no default to be reported still, as from nothing.
func TestMissingOverrideAfterAnEdit(t *testing.T) {
	ed := newEditor(map[string]string{
		"m.sv":   "module m #(parameter int W) (); endmodule\n",
		"mid.sv": "module mid; m u1(); m u2(); endmodule\n",
		"top.sv": "module top; mid a(); mid b(); m t1(); m t2(); endmodule\n",
	})
	want := []string{"1:15 u1", "1:23 u2", "1:33 t1", "1:41 t2"}
	edits := []func(){
		func() {},
		func() { ed.srcs["top.sv"] = "module top; mid a(); mid b(); m t1(); m t2(); logic z; endmodule\n" },
		func() { ed.srcs["mid.sv"] = "module mid; m u1(); m u2(); logic z; endmodule\n" },
		func() { ed.srcs["m.sv"] = "module m #(parameter int W) (); logic z; endmodule\n" },
		func() {},
	}
	for i, edit := range edits {
		edit()
		inc, ids, scr, sds := ed.elaborate(Options{CheckAssignments: true})
		if a, b := Dump(inc, ids), Dump(scr, sds); a != b {
			t.Fatalf("step %d: incremental elaboration differs from scratch:\n%s", i, firstDifference(b, a))
		}
		if got := missingOverrides(ids); !slices.Equal(got, want) {
			t.Errorf("step %d: reported %q, want %q", i, got, want)
		}
	}
}
