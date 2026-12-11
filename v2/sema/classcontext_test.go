package sema

import "testing"

// Where this, super and the members of an instance may be named, and the
// rules of class headers and constructors (LRM 8.4 to 8.26).
func TestClassContextRules(t *testing.T) {
	const ok = ""
	cases := []struct {
		name, src, want string
	}{
		{"this in a method", "module m; class C; int x; function int f(); return this.x; endfunction endclass endmodule", ok},
		{"this in a static method", "module m; class C; int x; static function int f(); return this.x; endfunction endclass endmodule", "class-rule"},
		{"this in a process", "module m; int x; initial x = this.x; endmodule", "class-rule"},
		{"instance property in a static method", "module m; class C; int p; static function int f(); return p; endfunction endclass endmodule", "class-rule"},
		{"static property in a static method", "module m; class C; static int p; static function int f(); return p; endfunction endclass endmodule", ok},
		{"a local hides the property", "module m; class C; int p; static function int f(); int p; p = 1; return p; endfunction endclass endmodule", ok},
		{"extends itself", "module m; class A extends A; endclass endmodule", "class-rule"},
		{"extends a cycle", "module m; typedef class B; class A extends B; endclass class B extends A; endclass endmodule", "class-rule,class-rule"},
		{"extends a non-class", "module m; typedef int t; class A extends t; endclass endmodule", "class-rule"},
		{"super without a base", "module m; class A; function void f(); super.f(); endfunction endclass endmodule", "class-rule"},
		{"super with a base", "module m; class B; function void f(); endfunction endclass class A extends B; function void f(); super.f(); endfunction endclass endmodule", ok},
		{"virtual outside a class", "module m; virtual function void f(); endfunction endmodule", "class-rule"},
		{"implements a class", "module m; class A; endclass class B implements A; endclass endmodule", "class-rule"},
		{"interface class extends a class", "module m; class A; endclass interface class I extends A; endclass endmodule", "class-rule"},
		{"override with another argument type", "module m; class A; virtual function int f(int a); return a; endfunction endclass class B extends A; virtual function int f(real a); return 0; endfunction endclass endmodule", "class-rule"},
		{"out of block return type", "module m; class C; extern function int f(); endclass function string C::f(); return \"\"; endfunction endmodule", "class-rule"},
		{"out of block argument type", "module m; class C; extern function int f(int a); endclass function int C::f(real a); return 0; endfunction endmodule", "class-rule"},
		{"out of block match", "module m; class C; extern function int f(int a); endclass function int C::f(int a); return a; endfunction endmodule", ok},
		{"constructor argument missing", "module m; class C; function new(int v); endfunction endclass C c; initial c = new; endmodule", "argument-count"},
		{"constructor argument given", "module m; class C; function new(int v = 1); endfunction endclass C c; initial begin c = new; c = new(2); end endmodule", ok},
		{"chaining omitted", "module m; class A; function new(int a); endfunction endclass class B extends A; function new(); endfunction endclass endmodule", "argument-count"},
		{"chaining by super.new", "module m; class A; function new(int a); endfunction endclass class B extends A; function new(); super.new(1); endfunction endclass endmodule", ok},
		{"chaining by the header", "module m; class A; function new(int a); endfunction endclass class B extends A(1); function new(); endfunction endclass endmodule", ok},
		{"new into an integer", "module m; int i; initial i = new; endmodule", "class-rule"},
		{"copy into an unrelated class", "module m; class A; endclass class B; endclass A a; B b; initial begin a = new; b = new a; end endmodule", "class-rule"},
		{"typed constructor of an unrelated class", "module m; class A; endclass class B; endclass A a; initial a = B::new; endmodule", "class-rule"},
		{"typed constructor of a subclass", "module m; class A; endclass class B extends A; endclass A a; initial a = B::new; endmodule", ok},
		{"const assigned outside", "module m; class C; const int a = 1; endclass C c; initial begin c = new; c.a = 2; end endmodule", "assign-to-constant"},
		{"const assigned in a method", "module m; class C; const int b; function void f(); b = 1; endfunction endclass endmodule", "assign-to-constant"},
		{"const assigned in the constructor", "module m; class C; const int b; function new(); b = 1; endfunction endclass endmodule", ok},
		{"const with a value assigned in the constructor", "module m; class C; const int a = 1; function new(); a = 2; endfunction endclass endmodule", "assign-to-constant"},
		{"a property through the class", "module m; class C; int n; endclass initial C::n = 4; endmodule", "invalid-expression"},
		{"a static property through the class", "module m; class C; static int n; endclass initial C::n = 4; endmodule", ok},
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

func TestClassSpecialisationRules(t *testing.T) {
	for _, c := range []struct{ name, src, want string }{
		{"no default not given", "module m; class Box #(type T); T v; endclass Box #() a; endmodule", "class-rule"},
		{"given by position", "module m; class Box #(type T); T v; endclass Box #(int) a; endmodule", ""},
		{"given by name", "module m; class Box #(type T); T v; endclass Box #(.T(int)) a; endmodule", ""},
		{"default taken", "module m; class Box #(type T = int); T v; endclass Box #() a; Box b; endmodule", ""},
		{"too many", "module m; class Box #(int N = 1); endclass Box #(1, 2) a; endmodule", "class-rule"},
		{"inside the class", "module m; class Box #(type T); Box next; endclass endmodule", ""},
	} {
		if got := codes(checkNames(t, c.src)); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestChainingOfExternConstructor(t *testing.T) {
	src := "module m; class A; function new(int a); endfunction endclass class B extends A; extern function new(); endclass function B::new(); super.new(1); endfunction endmodule"
	if got := codes(checkSrc(t, src)); got != "" {
		t.Errorf("got %q", got)
	}
}
