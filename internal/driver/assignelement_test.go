package driver

import (
	"context"
	"slices"
	"testing"
)

// A module, program or interface and an instance of one are no variables, however
// they are named (LRM 10.4). The checks of the source and of the elaborated design
// between them say so once for each write, and leave a write to something inside
// alone.
func TestAssignToADesignElement(t *testing.T) {
	for _, r := range []struct {
		name, src string
		want      []int // the lines of the errors
	}{
		{"a nested module", "module top; module a; module b; int x; endmodule endmodule\nassign a.b = 1; endmodule", []int{2}},
		{"a nested module, procedural", "module top; module a; module b; int x; endmodule endmodule\ninitial a.b = 2;\ninitial a.b <= 3; endmodule", []int{2, 3}},
		{"a program", "module top; program a; endprogram\ninitial top.a = 1; endmodule", []int{2}},
		{"a module with an instance of another name", "module top; module i; int x; endmodule i u();\ninitial top.i = 2; endmodule", []int{2}},
		{"an instance", "module t; endmodule module top; t u();\nassign top.u = 1; endmodule", []int{2}},
		{"an instance in one", "module s; endmodule module t; s v(); endmodule module top; t u();\ninitial u.v = 1; endmodule", []int{2}},
		{"an element of an instance array", "module t; endmodule module top; t u[2]();\ninitial top.u[0] = 1; endmodule", []int{2}},
		{"an interface instance", "interface t; endinterface module top; t u();\ninitial top.u = 1; endmodule", []int{2}},
		{"a nested interface", "module top; interface f; int x; endinterface f u();\ninitial top.f = 1; endmodule", []int{2}},
		{"a checker instance", "checker c; endchecker module top; c u();\ninitial top.u = 1; endmodule", []int{2}},
		{"the module itself", "module top;\ninitial $root.top = 1; endmodule", []int{2}},
		{"one of a concatenation", "module t; endmodule module top; t u(); int k;\ninitial {k, top.u} = 1; endmodule", []int{2}},
		{"a missing name in a nested module", "module top; module i; int x; endmodule\ninitial i.y = 2; endmodule", []int{2}},
		{"a missing name in an instance", "module t; int x; endmodule module top; t u();\ninitial top.u.y = 1; endmodule", []int{2}},
		{"a missing module", "module top;\nnosuch u();\ninitial top.u = 1; endmodule", []int{2}},
		{"a variable of a nested module", "module top; module i; int x; endmodule\ninitial begin i.x = 2; top.i.x = 3; end endmodule", nil},
		{"a variable of an instance", "module t; int x; endmodule module top; t u();\ninitial top.u.x = 1; endmodule", nil},
		{"a variable of an instance of a nested module", "module top; module i; int x; endmodule i u();\ninitial top.u.x = 1; endmodule", nil},
		{"a variable of an instance above of the name of a module", "module sub; module i; module b; endmodule endmodule i u();\ninitial i.b = 1; endmodule module other; int b; endmodule module top; other i(); sub s(); endmodule", nil},
		{"a variable of an instance that has a top's name", "module sub;\ninitial top.i = 1; endmodule module t; endmodule module w; int i; sub s(); endmodule module top; t i(); endmodule module r; w top(); endmodule", nil},
		{"a variable of an instance of a nested module that hides another", "module b; endmodule module n; b x(); endmodule module top; module n; int x; endmodule n u();\ninitial u.x = 1; endmodule", nil},
	} {
		res, err := Analyze(context.Background(), Options{Files: []string{write(t, t.TempDir(), "a.sv", r.src)}, Elaborate: true})
		if err != nil {
			t.Fatal(err)
		}
		var lines []int
		for _, d := range res.Diagnostics {
			lines = append(lines, d.Range.Line+1)
		}
		slices.Sort(lines)
		if !slices.Equal(lines, r.want) {
			t.Errorf("%s: errors on lines %v, want %v\n%v", r.name, lines, r.want, res.Diagnostics)
		}
	}
}
