package sema

import "testing"

// Rules of LRM chapters 10, 15 and 26.
func TestInterprocessAssignAndPackageRules(t *testing.T) {
	cases := []struct {
		name, src, want string
	}{
		{"semaphore method", "module m; semaphore s; initial s.lock(); endmodule", "invalid-expression"},
		{"semaphore get", "module m; semaphore s; initial s.get(1); endmodule", ""},
		{"semaphore get in a function", "module m; semaphore s; function void f(); s.get(); endfunction endmodule", "invalid-statement"},
		{"mailbox method", "module m; mailbox mb; initial mb.push(1); endmodule", "invalid-expression"},
		{"mailbox put argument", "module m; mailbox mb; initial mb.put(); endmodule", "argument-count"},
		{"triggered assigned", "module m; event e; initial e.triggered = 1; endmodule", "assign-to-constant"},
		{"trigger a non-event", "module m; int x; initial -> x; endmodule", "incompatible-types"},
		{"trigger an event", "module m; event e; initial -> e; endmodule", ""},
		{"wait_order non-event", "module m; event a; int x; initial wait_order (a, x); endmodule", "incompatible-types"},
		{"alias of a variable", "module m; logic a; wire b; alias a = b; endmodule", "invalid-expression"},
		{"alias of one net", "module m; wire a; alias a; endmodule", "invalid-expression"},
		{"alias widths", "module m; wire [3:0] a; wire [7:0] b; alias a = b; endmodule", "invalid-expression"},
		{"alias with itself", "module m; wire a; alias a = a; endmodule", "invalid-expression"},
		{"alias", "module m; wire a, b; alias a = b; endmodule", ""},
		{"assign to a net", "module m; wire w; initial assign w = 1'b1; endmodule", "invalid-lvalue"},
		{"force a net", "module m; wire w; initial force w = 1'b1; endmodule", ""},
		{"real &=", "module m; real r; initial r &= 1; endmodule", "invalid-expression"},
		{"dynamic continuous index", "module m; logic [3:0] v; int i; assign v[i] = 1'b0; endmodule", "invalid-lvalue"},
		{"concat count", "module m; int a [3]; initial a = {1, 2}; endmodule", "invalid-expression"},
		{"concat count right", "module m; int a [3]; initial a = {1, 2, 3}; endmodule", ""},
		{"untyped pattern", "module m; initial $display('{1, 2}); endmodule", "invalid-expression"},
		{"unknown package", "module m; import nosuch::*; endmodule", "undeclared-identifier"},
		{"unknown item", "package p; int a; endpackage module m; import p::nosuch; endmodule", "undeclared-identifier"},
		{"import conflicts with a local", "package p; int a; endpackage module m; int a; import p::a; endmodule", "undeclared-identifier"},
		{"two imports conflict", "package p; int a; endpackage package q; int a; endpackage module m; import p::a; import q::a; endmodule", "undeclared-identifier"},
		{"export not imported", "package p1; int a; endpackage package p2; export p1::a; endpackage", "undeclared-identifier"},
		{"export imported", "package p1; int a; endpackage package p2; import p1::a; export p1::a; endpackage", ""},
		{"net with an assignment in a package", "package p; wire w = 1'b0; endpackage", "invalid-type"},
		{"hierarchical reference in a package", "module top; int x; endmodule package p; int y = top.x; endpackage", "invalid-expression"},
	}
	for _, c := range cases {
		got := codes(checkSrc(t, c.src))
		if ds := checkNames(t, c.src); len(ds) > 0 {
			if got != "" {
				got += ","
			}
			got += codes(ds)
		}
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// A select reached through an interface port or an instance is not judged by
// the name it starts from (LRM 10.6).
func TestForceThroughAHierarchicalName(t *testing.T) {
	src := `interface ifc; wire [3:0] w; logic s; endinterface
module sub; wire [3:0] w; endmodule
module m(ifc p); sub u(); initial begin force p.w[0] = 1; force u.w[1] = 1; release p.w[0]; force p.s = 1; end endmodule`
	if got := codes(checkSrc(t, src)); got != "" {
		t.Errorf("got %q", got)
	}
}
