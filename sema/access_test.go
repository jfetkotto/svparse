package sema

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// accessErrors is the LRM 8.18 diagnostics CheckNames gives for src.
func accessErrors(t *testing.T, src string) []string {
	t.Helper()
	var out []string
	for _, d := range checkNames(t, src) {
		if d.Code == diag.CodeClassRule {
			out = append(out, d.Message)
		}
	}
	return out
}

const accessClasses = `
class base;
  local int lv;
  protected int pv;
  int v;
  local function int lf(); return 1; endfunction
  protected function int pf(); return 2; endfunction
  static local int ls;
  function int same(base other); return other.lv + other.pf(); endfunction
  extern function int outside();
  class inner;
    function int peek(base b); return b.lv; endfunction
  endclass
endclass
function int base::outside(); return lv + lf(); endfunction
class derived extends base;
  function int up(); return pv + pf() + this.pv + super.pf() + v; endfunction
endclass
`

// TestAccessAllowed covers the uses LRM 8.18 permits: a local member inside its
// own class (also through another object of the class, an out-of-block method
// and a nested class), a protected one in a derived class, and public members
// anywhere.
func TestAccessAllowed(t *testing.T) {
	src := accessClasses + `
module m;
  derived d;
  initial begin
    d = new;
    $display(d.v, d.up());
  end
endmodule`
	if got := accessErrors(t, src); len(got) != 0 {
		t.Errorf("unexpected access errors: %v", got)
	}
}

// TestAccessReported covers the uses LRM 8.18 forbids.
func TestAccessReported(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{"local property from outside", "$display(b.lv);", `local member "lv" of class base`},
		{"protected property from outside", "$display(b.pv);", `protected member "pv" of class base`},
		{"local method from outside", "$display(b.lf());", `local member "lf" of class base`},
		{"protected method from outside", "$display(b.pf());", `protected member "pf" of class base`},
		{"inherited protected through a derived handle", "$display(d.pv);", `protected member "pv" of class base`},
		{"static local through the class scope", "$display(base::ls);", `local member "ls" of class base`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := accessClasses + "module m; base b; derived d; initial begin " + tc.body + " end endmodule"
			got := accessErrors(t, src)
			if len(got) != 1 || !strings.Contains(got[0], tc.want) {
				t.Errorf("got %v, want one error containing %q", got, tc.want)
			}
		})
	}
}

// TestAccessLocalHiddenFromSubclass checks that a local member is not visible
// in a derived class, unqualified or through this, super or a call.
func TestAccessLocalHiddenFromSubclass(t *testing.T) {
	for _, use := range []string{"lv", "this.lv", "super.lv", "lf()", "super.lf()"} {
		t.Run(use, func(t *testing.T) {
			src := accessClasses + "class sub extends base; function int f(); return " + use + "; endfunction endclass"
			got := accessErrors(t, src)
			if len(got) != 1 || !strings.Contains(got[0], "local member") {
				t.Errorf("got %v, want one local member error", got)
			}
		})
	}
}

// TestAccessUnknownBaseNotReported checks that nothing is reported in a class
// whose base cannot be found, since what it inherits is unknown.
func TestAccessUnknownBaseNotReported(t *testing.T) {
	src := accessClasses + "class sub extends missing; function int f(base b); return b.lv; endfunction endclass"
	if got := accessErrors(t, src); len(got) != 0 {
		t.Errorf("unexpected access errors: %v", got)
	}
}

// TestScopeThroughTypeParameter reports nothing for "T::name" with T a type
// parameter: its members are those of each specialisation's type (LRM 8.25).
// A scope that is not declared at all is still reported.
func TestScopeThroughTypeParameter(t *testing.T) {
	src := `
class finder #(type T = int);
  static function void f();
    $display(T::type_name);
    void'(T::type_id::create("x"));
    T::set_value(T::count);
    $display(nopkg::x);
  endfunction
endclass`
	var got []string
	for _, d := range checkNames(t, src) {
		got = append(got, d.Message)
	}
	if len(got) != 1 || !strings.Contains(got[0], "nopkg::x") {
		t.Errorf("got %q, want only the nopkg::x error", got)
	}
}

// TestOutOfBlockMethodOfOpenClass says nothing about names in an out-of-block
// method of a class whose ancestry reaches a type parameter, as for the class
// body itself; a closed class's methods are still checked.
func TestOutOfBlockMethodOfOpenClass(t *testing.T) {
	src := `
class base; function string get_full_name(); return ""; endfunction endclass
class seq #(type BASE = base) extends BASE; endclass
class front extends seq #(base);
  extern function void f();
  extern task t();
endclass
function void front::f(); $display(get_full_name()); endfunction
task front::t(); inherited_task(); endtask
class plain; extern function void g(); endclass
function void plain::g(); $display(nosuch); endfunction`
	var got []string
	for _, d := range checkNames(t, src) {
		got = append(got, d.Message)
	}
	if len(got) != 1 || !strings.Contains(got[0], "nosuch") {
		t.Errorf("got %q, want only the nosuch error", got)
	}
}

// TestBuiltinClassIndexType indexes associative arrays by the built-in
// classes (LRM 7.8.1, 9.7), as UVM's tlm fifos do with [process].
func TestBuiltinClassIndexType(t *testing.T) {
	src := `
class f;
  protected bit pending[process];
  int waits[semaphore];
  function void g(); process p = process::self(); pending[p] = 1; endfunction
endclass`
	if ds := checkNames(t, src); len(ds) != 0 {
		t.Errorf("unexpected: %v", ds)
	}
}

// TestRandomizeArgumentsAreMembers looks up the arguments of
// "obj.randomize(v, w)" in the object's class (LRM 18.11).
func TestRandomizeArgumentsAreMembers(t *testing.T) {
	src := `
class a; rand int x; int v, w; endclass
module m; a obj = new; int ok;
  initial begin ok = obj.randomize(v, w); ok = obj.randomize(null); ok = obj.randomize(nosuch); end
endmodule`
	var got []string
	for _, d := range checkNames(t, src) {
		got = append(got, d.Message)
	}
	if len(got) != 1 || !strings.Contains(got[0], "nosuch") {
		t.Errorf("got %q, want only the nosuch error", got)
	}
}

// TestUpwardNamesLeftToElaboration does not report a hierarchical name whose
// first component is not visible where it is written (LRM 23.8), and records
// it for elaboration. A simple undeclared name is still reported.
func TestUpwardNamesLeftToElaboration(t *testing.T) {
	c := NewCompilation(Options{})
	c.AddFile(parseFile(t, "t.sv", "module m; initial $display(guts.link.cnt, nosuch); endmodule"))
	m := c.Model()
	var got []string
	for _, d := range m.CheckNames() {
		got = append(got, d.Message)
	}
	if len(got) != 1 || !strings.Contains(got[0], `"nosuch"`) {
		t.Errorf("got %q, want only the nosuch error", got)
	}
	refs := m.UpwardRefs()
	if len(refs) != 1 || strings.Join(refs[0].Path, ".") != "guts.link.cnt" {
		t.Errorf("upward refs: %+v", refs)
	}
}

// TestTypedefFromInterfacePort resolves "typedef port.type_t name;" to the
// type the port's interface declares (LRM 25.10), and reports a type the
// interface does not have.
func TestTypedefFromInterfacePort(t *testing.T) {
	src := `
interface types_if; typedef struct packed { logic [3:0] x; } id_t; endinterface
interface dec_if (types_if types);
  typedef types.id_t id_t;
  typedef types.nope_t bad_t;
  id_t id;
  initial id.x = 1;
endinterface`
	var got []string
	for _, d := range checkNames(t, src) {
		got = append(got, d.Message)
	}
	if len(got) != 1 || !strings.Contains(got[0], "nope_t") {
		t.Errorf("got %q, want only the nope_t error", got)
	}
}

// TestScopeRandomizeWithoutStd calls the scope randomize function with and
// without "std::" (LRM 18.12); its arguments are still bound.
func TestScopeRandomizeWithoutStd(t *testing.T) {
	src := `
module m; logic [7:0] v; int ok;
  initial begin ok = randomize(v); ok = std::randomize(v); void'(randomize(nosuch)); end
endmodule`
	var got []string
	for _, d := range checkNames(t, src) {
		got = append(got, d.Message)
	}
	if len(got) != 1 || !strings.Contains(got[0], "nosuch") {
		t.Errorf("got %q, want only the nosuch error", got)
	}
}

// TestShadowedDefinitionBodyUnchecked reports a module defined twice once,
// and does not check the second body against the first's names.
func TestShadowedDefinitionBodyUnchecked(t *testing.T) {
	c := NewCompilation(Options{})
	c.AddFile(parseFile(t, "t.sv", `
module a #(parameter int W = 1) (input logic [W-1:0] x); endmodule
module a #(parameter int N = 2) (input logic [N-1:0] y); assign y = N; initial y = 0; endmodule`))
	m := c.Model()
	got := append(append(c.Diagnostics(), m.CheckNames()...), m.CheckStatements()...)
	if len(got) != 1 || got[0].Code != diag.CodeDuplicateDefinition {
		t.Errorf("got %v, want only the duplicate definition", got)
	}
}

// TestUpwardCallsLeftToElaboration does not report a call of a task or
// function that no scope around it declares inside a module, and records it
// for elaboration to look for upward (LRM 23.8.1). In a package, which has
// nothing above it, the call is still reported (LRM 26.2), and where the name
// check reports no undeclared name (binsof in a cross) nothing is recorded.
func TestUpwardCallsLeftToElaboration(t *testing.T) {
	c := NewCompilation(Options{})
	c.AddFile(parseFile(t, "t.sv", `
package p; function automatic int g(); return f(1); endfunction endpackage
module m;
  int n;
  bit clk;
  bit [1:0] i, j;
  covergroup cg @(posedge clk);
    a: coverpoint i;
    b: coverpoint j;
    x: cross a, b { bins y = binsof(a); }
  endgroup
  initial begin n = up(1); poke(n); u.t(n); end
endmodule`))
	m := c.Model()
	var got []string
	for _, d := range m.CheckNames() {
		got = append(got, d.Clause+" "+d.Message)
	}
	if len(got) != 1 || got[0] != `26.2 function "f" is not declared` {
		t.Errorf("got %q, want only the error for f in the package", got)
	}
	var refs []string
	for _, r := range m.UpwardRefs() {
		refs = append(refs, fmt.Sprintf("%s %v", strings.Join(r.Path, "."), r.Call != nil))
	}
	if want := []string{"up true", "poke true", "u.t true"}; !slices.Equal(refs, want) {
		t.Errorf("upward refs %q, want %q", refs, want)
	}
}
