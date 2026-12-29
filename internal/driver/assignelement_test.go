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

// The first name of a path that leads out of the module is that of the nearest scope
// above an instance that has it, whatever kind of scope that is, before that of a
// module elsewhere (LRM 23.8, 23.9). So nothing is said of what the module of that
// name has, unless the path can only begin there.
func TestAssignByAnUpwardName(t *testing.T) {
	for _, r := range []struct {
		name, src string
		want      int
	}{
		{"a generate block above", "module fifo; endmodule module ram; fifo q(); endmodule module drv; initial ram.q = 1; endmodule module soc; if (1) begin : ram logic q; end drv d(); endmodule", 0},
		{"a generate block above, assign", "module fifo; endmodule module ram; fifo q(); endmodule module drv; assign ram.q = 1; endmodule module soc; if (1) begin : ram logic q; end drv d(); endmodule", 0},
		{"within the block", "module fifo; endmodule module ram; fifo q(); endmodule module drv; initial ram.q = 1; endmodule module soc; if (1) begin : ram logic q; drv d(); end endmodule", 0},
		{"a named block above", "module fifo; endmodule module ram; fifo q(); endmodule module drv; initial ram.q = 1; endmodule module soc; initial begin : ram logic q; end drv d(); endmodule", 0},
		{"a task above", "module fifo; endmodule module ram; fifo q(); endmodule module drv; initial ram.q = 1; endmodule module soc; task ram; logic q; endtask drv d(); endmodule", 0},
		{"a nested module above", "module fifo; endmodule module ram; fifo q(); endmodule module drv; initial ram.q = 1; endmodule module soc; module ram; logic q; endmodule drv d(); endmodule", 0},
		{"an instance above", "module fifo; endmodule module ram; fifo q(); endmodule module drv; initial ram.q = 1; endmodule module r2; logic q; endmodule module soc; r2 ram(); drv d(); endmodule", 0},
		{"a block, and a task of the module", "module ram; task q; endtask endmodule module drv; initial ram.q = 1; endmodule module soc; if (1) begin : ram logic q; end drv d(); endmodule", 0},
		{"a block, and a parameter of the module", "module ram; localparam q=0; endmodule module drv; initial ram.q = 1; endmodule module soc; if (1) begin : ram logic q; end drv d(); endmodule", 0},
		{"a block, and a block of the module", "module ram; if (1) begin : q end endmodule module drv; initial ram.q = 1; endmodule module soc; if (1) begin : ram logic q; end drv d(); endmodule", 0},
		{"a block nearer than the outer module", "module fifo; endmodule module ram; fifo q(); endmodule module soc; fifo q(); module n; initial soc.q = 1; endmodule if (1) begin : g if (1) begin : soc logic q; end n u(); end endmodule", 0},
		{"a variable of the module itself", "module fifo; endmodule module ram; fifo q(); endmodule module drv; logic q; initial drv.q = 1; endmodule module soc; if (1) begin : drv fifo q(); end drv d(); endmodule", 0},
		{"a block that is not there, and an instance above", "module r2; logic q; endmodule module drv; if (0) begin : ram task q; endtask end initial ram.q = 1; endmodule module soc; r2 ram(); drv d(); endmodule", 0},
		{"a block of the module, nothing above", "module drv; if (1) begin : ram task q; endtask end initial ram.q = 1; endmodule module soc; drv d(); endmodule", 1},
		{"an instance of a nested module that a block hides", "module leaf; endmodule module f; leaf x(); endmodule module top; module f; int x; endmodule if (1) begin : e f a(); initial a.x = 1; if (1) begin : f end end endmodule", 0},
		{"a top-level module that a nested one hides", "module c; int y; endmodule module e; initial c.y = 1; module c; int y; endmodule c u(); endmodule", 0},
		{"a nested module with no instance of its name", "module e; initial c.y = 1; module c; int y; endmodule c u(); endmodule", 1},
		{"a block that lacks it, reported once", "module top; initial begin : b int x; b.y = 1; end endmodule", 1},
		{"a generate block that lacks it, reported once", "module top; if (1) begin : b int x; end initial b.y = 1; endmodule", 1},
		{"no scope above", "module fifo; endmodule module ram; fifo q(); endmodule module drv; initial ram.q = 1; endmodule module soc; drv d(); endmodule", 1},
		{"nothing above", "module fifo; endmodule module ram; fifo q(); endmodule module drv; initial ram.q = 1; endmodule ", 1},
		{"the module itself, and a block above", "module fifo; endmodule module ram; fifo q(); endmodule module drv; fifo q(); initial drv.q = 1; endmodule module soc; if (1) begin : drv logic q; end drv d(); endmodule", 1},
		{"the module itself, and an instance above", "module fifo; endmodule module ram; fifo q(); endmodule module r2; logic q; endmodule module drv; fifo q(); initial drv.q = 1; endmodule module soc; r2 drv(); drv d(); endmodule", 1},
		{"the module itself, a top", "module fifo; endmodule module ram; fifo q(); endmodule module drv; fifo q(); initial drv.q = 1; endmodule", 1},
		{"from the root", "module fifo; endmodule module ram; fifo q(); endmodule module drv; initial $root.ram.q = 1; endmodule module soc; if (1) begin : ram logic q; end drv d(); endmodule", 1},
		{"an instance in the outer module", "module fifo; endmodule module ram; fifo q(); endmodule module h; fifo q(); endmodule module soc; h k(); module n; initial k.q = 1; endmodule endmodule", 1},
		{"an instance in the module, and a block above", "module fifo; endmodule module ram; fifo q(); endmodule module drv; ram ram(); initial ram.q = 1; endmodule module soc; if (1) begin : ram logic q; end drv d(); endmodule", 1},
		{"a block, and an interface", "interface ram; logic q; endinterface module drv; initial ram.x = 1; endmodule module soc; if (1) begin : ram logic x; end drv d(); endmodule", 0},
		{"a block, and a const of the module", "module ram; const int q=1; endmodule module drv; initial ram.q = 1; endmodule module soc; if (1) begin : ram logic q; end drv d(); endmodule", 0},
		{"a block above, force", "module fifo; endmodule module ram; fifo q(); endmodule module drv; initial force ram.q = 1; endmodule module soc; if (1) begin : ram logic q; end drv d(); endmodule", 0},
		{"an interface, no scope above", "interface ram; logic q; endinterface module drv; initial ram.x = 1; endmodule module soc; drv d(); endmodule", 1},
		{"a const, no scope above", "module ram; const int q=1; endmodule module drv; initial ram.q = 1; endmodule module soc; drv d(); endmodule", 1},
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
