package sema

import (
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// Class objects in constant functions (LRM 8).
const classFuncs = `
module top;
  typedef struct { int a; int b; } pair_t;

  class base_c;
    int v = 1;
    int k;
    static int made = 0;
    function new(int k0 = 3);
      k = k0;
      made++;
    endfunction
    virtual function int kind();
      return 1;
    endfunction
    function int plain();
      return 10;
    endfunction
    function int both();
      return kind() * 100 + plain();
    endfunction
  endclass

  class child_c extends base_c;
    int w = v + 5;
    function new(int k0);
      super.new(k0 * 2);
      w = w + k;
    endfunction
    function int kind();
      return 2;
    endfunction
    function int plain();
      return 20;
    endfunction
    function int up();
      return super.kind();
    endfunction
  endclass

  class fixed_c extends base_c(7);
  endclass

  class node_c;
    int val;
    node_c next;
  endclass

  class builder_c;
    pair_t p;
    int q[$];
    function builder_c set_a(int a);
      p.a = a;
      return this;
    endfunction
    function builder_c set_b(int b);
      this.p.b = b;
      return this;
    endfunction
    function pair_t get();
      return p;
    endfunction
  endclass

  function automatic int ctor_args();
    base_c x = new(4);
    base_c y = new;
    return x.k * 10 + y.k;
  endfunction
  function automatic int chain();
    child_c c = new(5);
    return c.k * 100 + c.w;
  endfunction
  function automatic int virtual_call();
    base_c b;
    child_c c = new(1);
    b = c;
    return b.kind() * 1000 + b.plain() * 10 + c.up();
  endfunction
  function automatic int inner_dispatch();
    child_c c = new(1);
    base_c b = c;
    return b.both();
  endfunction
  function automatic int shared();
    base_c a = new;
    base_c b = a;
    b.v = 42;
    return a.v;
  endfunction
  function automatic int copy();
    base_c a = new;
    base_c b = new a;
    b.v = 42;
    return a.v * 100 + b.v;
  endfunction
  function automatic int null_check();
    base_c a;
    int r = (a == null) ? 1 : 0;
    a = new;
    if (a != null) r += 10;
    return r;
  endfunction
  function automatic int statics();
    base_c a = new;
    base_c b = new;
    return base_c::made;
  endfunction
  function automatic int extends_args();
    fixed_c f = new;
    return f.k;
  endfunction
  function automatic int list();
    node_c head, n;
    int sum = 0;
    for (int i = 1; i <= 4; i++) begin
      n = new;
      n.val = i;
      n.next = head;
      head = n;
    end
    for (n = head; n != null; n = n.next) sum = sum * 10 + n.val;
    return sum;
  endfunction
  function automatic pair_t build();
    builder_c b = new;
    void'(b.set_a(3).set_b(4));
    b.q.push_back(1);
    return b.get();
  endfunction
  function automatic int null_read();
    base_c a;
    return a.v;
  endfunction
  function automatic base_c leak();
    base_c a = new;
    return a;
  endfunction
  localparam pair_t P = build();
  localparam bit HOLDS = leak() != null;
endmodule
`

func TestConstantFunctionClasses(t *testing.T) {
	m, c := model(t, classFuncs)
	top := defScope(t, m, c, "top")
	for _, tc := range []struct {
		expr string
		want int64
	}{
		{"ctor_args()", 43},
		{"chain()", 10*100 + 1 + 5 + 10},
		{"virtual_call()", 2000 + 100 + 1},
		{"inner_dispatch()", 2*100 + 10},
		{"shared()", 42},
		{"copy()", 142},
		{"null_check()", 11},
		{"statics()", 2},
		{"extends_args()", 7},
		{"list()", 4321},
		{"P.a * 10 + P.b", 34},
		{"HOLDS", 1},
	} {
		got, ds := m.Eval(top, parseExprText(t, tc.expr), nil)
		if len(ds) != 0 {
			t.Errorf("%s: diagnostics %v", tc.expr, ds)
			continue
		}
		if n, ok := got.Int64(); !ok || n != tc.want {
			t.Errorf("%s = %v, want %d", tc.expr, got, tc.want)
		}
	}
	for _, tc := range []struct{ expr, msg string }{
		{"null_read()", "null handle"},
		{"leak()", "cannot leave"},
	} {
		_, ds := m.Eval(top, parseExprText(t, tc.expr), nil)
		if len(ds) == 0 || ds[0].Code != diag.CodeNotConstant || !strings.Contains(ds[0].Message, tc.msg) {
			t.Errorf("%s: want %q, got %v", tc.expr, tc.msg, ds)
		}
	}
}

// A call memoized outside class parameter evaluation must not hide a
// nonlocal variable from the check inside it (LRM 13.4.3).
func TestClassArgumentMemo(t *testing.T) {
	m, c := model(t, `module top;
  class A; static int z=5; endclass
  function automatic int read_z(); return A::z; endfunction
endmodule`)
	b := m.newBinder(defScope(t, m, c, "top"))
	defer b.evaluation()()
	e := b.bindSelf(parseExprText(t, "read_z()"))
	if _, ok := b.eval(e); !ok || len(b.env.memo) == 0 {
		t.Fatalf("call not memoized: %v", b.diags())
	}
	defer b.forbidStaticReads()()
	if _, ok := b.eval(e); ok || len(b.diags()) != 1 || b.diags()[0].Clause != "13.4.3" {
		t.Fatalf("expected nonlocal static read, got %v", b.diags())
	}
}

// Only the matching definition in the class's enclosing scope supplies
// a body, even for a query before declaration checks (LRM 8.24, 13.4.3).
func TestExternStaticBody(t *testing.T) {
	const src = `package p;
  class A; extern static function int f(int a=2); endclass
  function int A::f(int a); return 99; endfunction
endpackage
class A; extern static function int f(int a=2); endclass
`
	const body = "function int A::f(int a); int b=a+1; f=b; endfunction\n"
	for name, def := range map[string]string{
		"matching":        body,
		"missing":         "",
		"duplicate":       body + body,
		"wrong count":     "function int A::f(); return 1; endfunction",
		"wrong direction": "function int A::f(output int a); return 1; endfunction",
		"wrong type":      "function byte A::f(int a); return 1; endfunction",
		"wrong default":   "function int A::f(int a=3); return a; endfunction",
	} {
		t.Run(name, func(t *testing.T) {
			m, c := model(t, src+def+"\nmodule top; endmodule")
			got, ds := m.Eval(defScope(t, m, c, "top"), parseExprText(t, "A::f()"), nil)
			if name == "matching" {
				if n, ok := got.Int64(); !ok || n != 3 || len(ds) != 0 {
					t.Fatalf("got %v %v, want 3", got, ds)
				}
			} else if len(ds) == 0 || ds[0].Code != diag.CodeNotConstant {
				t.Fatalf("expected a nonconstant call, got %v %v", got, ds)
			}
		})
	}
}

// An extern method's argument and return types must match after resolving
// typedefs in the specialization of the call (LRM 8.24, 6.22.1).
func TestExternStaticTypes(t *testing.T) {
	for _, tc := range []struct {
		header string
		valid  bool
	}{
		{"I A::f(I x)", true},
		{"A::T A::f(T x)", true},
		{"B A::f(int x)", false},
		{"int A::f(B x)", false},
		{"int unsigned A::f(int x)", false},
		{"int A::f(int unsigned x)", false},
	} {
		t.Run(tc.header, func(t *testing.T) {
			m, c := model(t, `typedef int I; typedef byte B;
class A #(int N=7);
  typedef int T;
  extern static function int f(int x);
endclass
function `+tc.header+`; return N+x; endfunction
module top; endmodule`)
			got, ds := m.Eval(defScope(t, m, c, "top"), parseExprText(t, "A#(13)::f(2)"), nil)
			if tc.valid {
				if n, ok := got.Int64(); !ok || n != 15 || len(ds) != 0 {
					t.Fatalf("got %v %v, want 15", got, ds)
				}
			} else if len(ds) == 0 || ds[0].Clause != "8.24" {
				t.Fatalf("expected an extern mismatch, got %v %v", got, ds)
			}
		})
	}
}

// A local or formal with the same name as a static property remains local
// to the constant function (LRM 13.4.3).
func TestExternStaticShadowing(t *testing.T) {
	m, c := model(t, `class A #(int N=7);
  static int z=4;
  typedef bit [N:1] T;
  extern static function T f(int x=2);
  extern static function int g(int z);
endclass
function A::T A::f(int x);
  if (x == 0) begin int z=1; return z; end
  return '1;
endfunction
function int A::g(int z); return z; endfunction
module top; endmodule`)
	top := defScope(t, m, c, "top")
	for expr, want := range map[string]int64{"A#(9)::f()": 511, "A#(9)::f(0)": 1, "A#(9)::g(17)": 17} {
		got, ds := m.Eval(top, parseExprText(t, expr), nil)
		if n, ok := got.Int64(); !ok || n != want || len(ds) != 0 {
			t.Errorf("%s: got %v %v, want %d", expr, got, ds, want)
		}
	}
}

// LRM 13.4.3 applies to references in skipped code and functions called
// there. Inspecting a recursive call must not execute it or loop forever.
func TestExternSkippedReferences(t *testing.T) {
	for _, tc := range []struct {
		name, arg, skipped string
		valid              bool
	}{
		{"module default", "g", "return 1;", false},
		{"module variable", "1", "return g;", false},
		{"qualified static", "1", "return A::v;", false},
		{"helper", "1", "return h();", false},
		{"recursive helper", "1", "return r();", true},
		{"array index", "1", "int a[2]='{v:1,default:2}; return a[0];", false},
		{"array assignment", "1", "int a[2]; a='{v:1,default:2}; return a[0];", false},
		{"struct member", "1", "struct {int v;} a='{v:1}; return a.v;", true},
		{"shadowed variable", "1", "int g=1; return g;", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, c := model(t, `module top;
  int g;
  class A;
    static int v;
    static function int h(); return v; endfunction
    static function int r(); return r(); endfunction
    extern static function int f(int x=`+tc.arg+`);
  endclass
  function int A::f(int x);
    if (x==0) begin `+tc.skipped+` end
    return x;
  endfunction
endmodule`)
			got, ds := m.Eval(defScope(t, m, c, "top"), parseExprText(t, "A::f(5)"), nil)
			if tc.valid {
				if n, ok := got.Int64(); !ok || n != 5 || len(ds) != 0 {
					t.Fatalf("got %v %v, want 5", got, ds)
				}
			} else if len(ds) == 0 || ds[0].Clause != "13.4.3" {
				t.Fatalf("expected a nonlocal reference, got %v %v", got, ds)
			}
		})
	}
}

// LRM 10.9.1 and 10.9.2 give the same name different meanings in a
// nested assignment pattern according to the target of each item.
func TestExternSkippedPatternTypes(t *testing.T) {
	for _, tc := range []struct {
		name, stmt string
		field      bool
	}{
		{"argument", "return h('{z:1,default:2});", false},
		{"named argument", "return h(.a('{z:1,default:2}));", false},
		{"nested", "int a[1][2]='{'{z:1,default:2}}; return 0;", false},
		{"field assignment", "S a; a.v='{z:1,default:2}; return 0;", false},
		{"nested field", "S a='{v:'{z:1,default:2}}; return 0;", false},
		{"helper result", "V a=values(); return 0;", false},
		{"struct argument", "return field('{z:1,default:2});", true},
		{"nested struct", "P a[1]='{'{z:1,default:2}}; return 0;", true},
	} {
		for _, decl := range []string{"int", "localparam int"} {
			t.Run(tc.name+"/"+decl, func(t *testing.T) {
				m, c := model(t, `module top;
  `+decl+` z=0;
  typedef int V[2];
  typedef struct {int v[2];} S;
  typedef struct {int z; int b;} P;
  function automatic int h(int a[2]); return a[0]; endfunction
  function automatic int field(P a); return a.z; endfunction
  function automatic V values(); return '{z:1,default:2}; endfunction
  class C; extern static function int f(int x=3); endclass
  function int C::f(int x);
    if (!x) begin `+tc.stmt+` end
    return x;
  endfunction
endmodule`)
				got, ds := m.Eval(defScope(t, m, c, "top"), parseExprText(t, "C::f()"), nil)
				if decl == "int" && !tc.field {
					if len(ds) == 0 || ds[0].Clause != "13.4.3" {
						t.Fatalf("expected a nonlocal reference, got %v %v", got, ds)
					}
				} else if n, ok := got.Int64(); !ok || n != 3 || len(ds) != 0 {
					t.Fatalf("got %v %v, want 3", got, ds)
				}
			})
		}
	}
}

// A call in a skipped branch must be constant for the type actually
// supplied to the class (LRM 6.20.3, 13.4.3).
func TestExternSkippedTypeParameterCall(t *testing.T) {
	m, c := model(t, `module top;
  int z=0;
  class H; static function int h(); return z; endfunction endclass
  class J; static function int h(); return 3; endfunction endclass
  class C #(type T=J); extern static function int f(int x=3); endclass
  function int C::f(int x);
    if (!x) return T::h();
    return x;
  endfunction
endmodule`)
	top := defScope(t, m, c, "top")
	for _, typ := range []string{"J", "H", "J"} {
		got, ds := m.Eval(top, parseExprText(t, "C#("+typ+")::f()"), nil)
		if typ == "H" {
			if len(ds) == 0 || ds[0].Clause != "13.4.3" {
				t.Fatalf("expected a nonlocal reference, got %v %v", got, ds)
			}
		} else if n, ok := got.Int64(); !ok || n != 3 || len(ds) != 0 {
			t.Fatalf("got %v %v, want 3", got, ds)
		}
	}
}

// A skipped call uses its own specialization for formal argument types
// and calls in its body, even after visiting the same declaration in
// another specialization or through inheritance (LRM 8.13, 8.25, 10.9, 13.4.3).
func TestExternSkippedSpecializedHelpers(t *testing.T) {
	for _, tc := range []struct {
		name, extends, expr string
		valid               bool
	}{
		{"structure", "", "D#(S)::h('{z:1,default:2})", true},
		{"array", "", "D#(V)::h('{z:1,default:2})", false},
		{"both targets", "", "D#(S)::h('{z:1,default:2}) + D#(V)::h('{z:1,default:2})", false},
		{"local", "", "D#(S,J)::g()", true},
		{"nonlocal", "", "D#(S,H)::g()", false},
		{"local first", "", "D#(S,J)::g() + D#(S,H)::g()", false},
		{"nonlocal first", "", "D#(S,H)::g() + D#(S,J)::g()", false},
		{"inherited structure", "extends D#(S,J)", "h('{z:1,default:2})", true},
		{"inherited array", "extends D#(V,J)", "h('{z:1,default:2})", false},
		{"inherited local", "extends D#(S,J)", "g()", true},
		{"inherited nonlocal", "extends D#(S,H)", "g()", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, c := model(t, `module top;
  int z=0;
  typedef struct {int z; int y;} S;
  typedef int V[2];
  class H; static function int h(); return z; endfunction endclass
  class J; static function int h(); return 3; endfunction endclass
  class D #(type T=S, type U=J);
    static function int h(T a); return 1; endfunction
    static function int g(); return U::h(); endfunction
  endclass
  class C `+tc.extends+`; extern static function int f(int x=3); endclass
  function int C::f(int x);
    if (!x) return `+tc.expr+`;
    return x;
  endfunction
endmodule`)
			got, ds := m.Eval(defScope(t, m, c, "top"), parseExprText(t, "C::f()"), nil)
			if tc.valid {
				if n, ok := got.Int64(); !ok || n != 3 || len(ds) != 0 {
					t.Fatalf("got %v %v, want 3", got, ds)
				}
			} else if len(ds) == 0 || ds[0].Clause != "13.4.3" {
				t.Fatalf("expected a nonlocal reference, got %v %v", got, ds)
			}
		})
	}
}

// A repeated specialization needs only one visit. A chain of different
// specializations still has to stop, even if no call executes (LRM 8.25).
func TestExternSkippedSpecializationCycle(t *testing.T) {
	for _, next := range []string{"1-I", "I+1"} {
		m, c := model(t, `module top;
  class D #(int I=0);
    static function int h(); return D#(`+next+`)::h(); endfunction
  endclass
  class C; extern static function int f(int x=3); endclass
  function int C::f(int x);
    if (!x) return D#(1)::h();
    return x;
  endfunction
endmodule`)
		got, ds := m.Eval(defScope(t, m, c, "top"), parseExprText(t, "C::f()"), nil)
		if next == "1-I" {
			if n, ok := got.Int64(); !ok || n != 3 || len(ds) != 0 {
				t.Fatalf("got %v %v, want 3", got, ds)
			}
		} else if len(ds) == 0 || ds[0].Code != diag.CodeConstantLimit {
			t.Fatalf("expected a work limit, got %v %v", got, ds)
		}
	}
}

// T selects the method, whose declaring specialization supplies the
// default even when a derived class inherits it (LRM 8.13, 8.23, 13.5.3).
func TestConstantTypeParameterCall(t *testing.T) {
	m, c := model(t, `module top;
  class J #(int N=1);
    extern static function int h(int a=N, int b=1);
  endclass
  function int J::h(int a, int b); return N*100+a*10+b; endfunction
  class D extends J#(7); endclass
  typedef J#(4) A;
  class C #(type T=J#(2));
    static function int f(int n=3); return T::h(.b(n)); endfunction
    extern static function int g(int n=3);
  endclass
  function int C::g(int n); int v=T::h(n); return v; endfunction
endmodule`)
	top := defScope(t, m, c, "top")
	for _, tc := range []struct {
		expr string
		want int64
	}{
		{"C#(D)::f()", 773}, {"C#(A)::g(6)", 461},
		{"C#()::f()", 223}, {"C#(J#(5))::g()", 531},
		{"C#(D)::g()", 731}, {"C#(A)::f(9)", 449},
	} {
		got, ds := m.Eval(top, parseExprText(t, tc.expr), nil)
		if n, ok := got.Int64(); !ok || n != tc.want || len(ds) != 0 {
			t.Errorf("%s got %v %v, want %d", tc.expr, got, ds, tc.want)
		}
	}
}

// An invalid selection must never get the default helper's value (LRM
// 8.18, 8.23, 13.4.3). Recursive calls share the caller's depth limit.
func TestInvalidConstantTypeParameterCall(t *testing.T) {
	m, c := model(t, `module top;
  class J; static function int h(); return 3; endfunction endclass
  class C #(type T=J);
    static function int f(); return T::h(); endfunction
    extern static function int g();
  endclass
  function int C::g(); return T::h(); endfunction
  class Missing; endclass
  class Field; static int h=4; endclass
  class Task; static task h(); endtask endclass
  class Instance; function int h(); return 4; endfunction endclass
  class Hidden; local static function int h(); return 4; endfunction endclass
  class Restricted; protected static function int h(); return 4; endfunction endclass
  class State; static int v=4; static function int h(); return v; endfunction endclass
  class Arg; static function int h(int x); return x; endfunction endclass
  class Cycle; static function int h(); return C#(Cycle)::f(); endfunction endclass
endmodule`)
	top := defScope(t, m, c, "top")
	for _, typ := range []string{"int", "Missing", "Field", "Task", "Instance", "Hidden", "Restricted", "State", "Arg", "Cycle"} {
		for _, fn := range []string{"f", "g"} {
			expr := "C#(" + typ + ")::" + fn + "()"
			got, ds := m.Eval(top, parseExprText(t, expr), nil)
			if !got.Invalid() {
				t.Errorf("%s supplied %v, diagnostics %v", expr, got, ds)
			}
			if typ == "Cycle" && (len(ds) == 0 || ds[0].Code != diag.CodeConstantLimit) {
				t.Errorf("%s expected a call limit, got %v", expr, ds)
			}
		}
	}
}

// The caller cannot combine a constant helper with a static property,
// but a local variable of the same name is permitted (LRM 13.4.3).
func TestConstantTypeParameterCallerReads(t *testing.T) {
	m, c := model(t, `module top;
  class J; static function int h(); return 3; endfunction endclass
  class C #(type T=J);
    static int z=4;
    static function int f(); return z+T::h(); endfunction
    static function int g(); return T::h()+z; endfunction
    static function int k(); int z=5; return T::h()+z; endfunction
  endclass
endmodule`)
	top := defScope(t, m, c, "top")
	for _, fn := range []string{"f", "g", "k"} {
		got, ds := m.Eval(top, parseExprText(t, "C#(J)::"+fn+"()"), nil)
		if fn == "k" {
			if n, ok := got.Int64(); !ok || n != 8 || len(ds) != 0 {
				t.Errorf("local z got %v %v, want 8", got, ds)
			}
		} else if !got.Invalid() || len(ds) == 0 || ds[0].Clause != "13.4.3" {
			t.Errorf("%s got %v %v, want a nonlocal read", fn, got, ds)
		}
	}
}

// LRM 13.4.3 constrains invocations even in skipped branches. Check
// the selected method and its arguments without running recursive calls.
func TestSkippedClassCall(t *testing.T) {
	for _, tc := range []struct {
		method, args, clause string
	}{
		{"", "", "8.23"},
		{"static int bad;", "", "8.23"},
		{"static task bad(); endtask", "", "8.23"},
		{"function int bad(); return 1; endfunction", "", "8.23"},
		{"local static function int bad(); return 1; endfunction", "", "8.18"},
		{"protected static function int bad(); return 1; endfunction", "", "8.18"},
		{"static function int bad(int x); return x; endfunction", "", "13.5.3"},
		{"static function int bad(int x); return x; endfunction", "1,2", "13.5"},
		{"static function int bad(int x); return x; endfunction", "null", "6.22.3"},
		{"static function int bad(int x); return x; endfunction", ".x(null)", "6.22.3"},
		{"static function int bad(H x); return 1; endfunction", "null", ""},
		{"static function int bad(int x=4); return x; endfunction", ".y(2)", "13.5.4"},
		{"static function int bad(int x=4); return x; endfunction", ".x(),.x(2)", "13.5.4"},
		{"static function int bad(int x=4); return x; endfunction", ".x()", ""},
		{"static function void bad(int x); return; endfunction", "1", "13.4.1"},
		{`static function string bad(int x); return "abc"; endfunction`, "1", "6.22.4"},
		{"static function int bad(int x); fork begin end join_none return 3; endfunction", "1", "13.4.3"},
		{"static function int bad(int x); begin end return 3; endfunction", "1", ""},
		{"static function int bad(int x); return $urandom(); endfunction", "1", "13.4.3"},
		{"static function int bad(int x); return $clog2(4); endfunction", "1", ""},
		{"static function int q(output int a); a=0; return 3; endfunction static function int bad(int x); int v; return q(v); endfunction", "1", "13.4.3"},
		{"static function int q(input int a); return a; endfunction static function int bad(int x); return q(x); endfunction", "1", ""},
		{"static function int bad(int x=4); return x; endfunction", ".x(2),.x(3)", "13.5.4"},
		{"static function int bad(output int x); return 0; endfunction", "v", "13.4.3"},
		{"static function int bad(inout int x); return x; endfunction", "v", "13.4.3"},
		{"static function int bad(ref int x); return x; endfunction", "v", "13.4.3"},
		{"static function int bad(int x=4); return bad(x+1); endfunction", "", ""},
		{"static function int bad(int x); return x; endfunction", ".x(v)", ""},
	} {
		source := `module top;
  class J; static function int h(); return 3; endfunction endclass
  class H extends J; ` + tc.method + ` endclass
  class C #(type T=J);
    static function int f(); int v=2; if (0) return T::bad(` + tc.args + `); return T::h(); endfunction
    extern static function int g();
  endclass
  function int C::g(); int v=2; if (0) return T::bad(` + tc.args + `); return T::h(); endfunction
  class D #(type T=J);
    static function int f(); if (0) return C#(T)::f(); return T::h(); endfunction
  endclass
endmodule`
		for _, qualifier := range []string{"T", "H"} {
			clause := tc.clause
			if qualifier == "H" && (tc.method == "" || tc.method == "static int bad;") {
				clause = "13.5" // missing or non-callable direct target
			}
			m, c := model(t, strings.ReplaceAll(source, "T::", qualifier+"::"))
			top := defScope(t, m, c, "top")
			for _, expr := range []string{"C#(H)::f()", "C#(H)::g()", "D#(H)::f()"} {
				got, ds := m.Eval(top, parseExprText(t, expr), nil)
				if clause == "" {
					if n, ok := got.Int64(); !ok || n != 3 || len(ds) != 0 {
						t.Errorf("%s:: in %s %s got %v %v, want 3", qualifier, expr, tc.method, got, ds)
					}
				} else if !got.Invalid() || len(ds) == 0 || ds[0].Clause != clause {
					t.Errorf("%s:: in %s %s got %v %v, want error citing %s", qualifier, expr, tc.method, got, ds, clause)
				}
			}
		}
	}
}

// A void helper can be called as a statement (LRM 13.4.1).
func TestSkippedTypeParameterStatement(t *testing.T) {
	m, c := model(t, `module top;
  class J;
    static function void p(int x); return; endfunction
    static function int h(); return 3; endfunction
  endclass
  class C #(type T=J);
    static function int f(); if (0) T::p(1); return T::h(); endfunction
  endclass
endmodule`)
	got, ds := m.Eval(defScope(t, m, c, "top"), parseExprText(t, "C#(J)::f()"), nil)
	if n, ok := got.Int64(); !ok || n != 3 || len(ds) != 0 {
		t.Errorf("got %v %v, want 3", got, ds)
	}
}

// A call of a void function must be a statement. A call used as an
// initializer or assigned to a variable must also provide a compatible
// result even in a skipped block (LRM 13.4.1, 6.22.3).
func TestClassCallContext(t *testing.T) {
	for _, tc := range []struct {
		typ, helper, body, clause string
	}{
		{"void", "return;", "return 1+T::p(1);", "13.4.1"},
		{"void", "return;", "if (T::p(1)) return 2;", "13.4.1"},
		{"void", "return;", "v=T::p(1);", "13.4.1"},
		{"void", "return;", "int a=T::p(1); return a;", "13.4.1"},
		{"string", `return "abc";`, "v=T::p(1);", "6.22.4"},
		{"string", `return "abc";`, "int a=T::p(1); return a;", "6.22.4"},
		{"string", `return "abc";`, "string a=T::p(1); return a.len();", ""},
		{"int", `return $fopen("test.txt");`, "return T::p(1);", "13.4.3"},
		{"int", "int seed=1; return $dist_uniform(seed,1,4);", "return T::p(1);", "13.4.3"},
		{"int", `$display("debug"); return $bits(int);`, "return T::p(1);", ""},
		{"int", "return $countones($unsigned(x));", "return T::p(1);", ""},
		{"int", "return x;", "return T::p(, .x(1));", "13.5.4"},
		{"int", "return x;", "return T::p(, .y(1));", ""},
	} {
		source := `module top;
  class H;
    static function ` + tc.typ + ` p(int x=3, int y=1); ` + tc.helper + ` endfunction
    static function int h(); return 3; endfunction
  endclass
  class C #(type T=H);
    static function int f(int run);
      int v;
      if (run) begin ` + tc.body + ` end
      return T::h();
    endfunction
    extern static function int g(int run);
  endclass
  function int C::g(int run);
    int v;
    if (run) begin ` + tc.body + ` end
    return T::h();
  endfunction
endmodule`
		for _, qualifier := range []string{"T", "H"} {
			m, c := model(t, strings.ReplaceAll(source, "T::", qualifier+"::"))
			top := defScope(t, m, c, "top")
			exprs := []string{"C#(H)::f(0)", "C#(H)::g(0)"}
			if strings.Contains(tc.body, "(,") {
				exprs = append(exprs, "C#(H)::f(1)", "C#(H)::g(1)")
			}
			for _, expr := range exprs {
				got, ds := m.Eval(top, parseExprText(t, expr), nil)
				if tc.clause == "" {
					if n, ok := got.Int64(); !ok || n != 3 || len(ds) != 0 {
						t.Errorf("%s:: in %s %v got %v %v, want 3", qualifier, expr, tc, got, ds)
					}
				} else if !got.Invalid() || len(ds) == 0 || ds[0].Clause != tc.clause {
					t.Errorf("%s:: in %s %v got %v %v, want error citing %s", qualifier, expr, tc, got, ds, tc.clause)
				}
			}
		}
	}
}

// A module or package function is subject to the same restrictions as
// a static caller, even if the only class call is skipped (LRM 13.4.3).
func TestSkippedClassCallOutsideClass(t *testing.T) {
	for _, helper := range []string{"$clog2(8)", "$urandom()"} {
		m, c := model(t, `package pkg;
  class J; static function int p(); return `+helper+`; endfunction endclass
  function automatic int g(); if (0) return J::p(); return 3; endfunction
endpackage
module top;
  function automatic int f(); if (0) return pkg::J::p(); return 3; endfunction
endmodule`)
		top := defScope(t, m, c, "top")
		for _, expr := range []string{"f()", "pkg::g()"} {
			got, ds := m.Eval(top, parseExprText(t, expr), nil)
			if helper == "$urandom()" {
				if !got.Invalid() || len(ds) == 0 || ds[0].Clause != "13.4.3" {
					t.Errorf("%s got %v %v, want nonconstant call", expr, got, ds)
				}
			} else if n, ok := got.Int64(); !ok || n != 3 || len(ds) != 0 {
				t.Errorf("%s got %v %v, want 3", expr, got, ds)
			}
		}
	}
}

// Static stores invalidate earlier results. Exercise the interpreter
// directly so the test does not require a class-qualified helper that
// modifies a nonlocal variable to be a constant function (LRM 13.4.3).
func TestStaticStoreInvalidatesMemo(t *testing.T) {
	m, c := model(t, `module top;
  class C;
    static int n;
    function new(); n++; endfunction
  endclass
  function automatic int give_three(); return 3; endfunction
  function automatic int make_c(); C obj = new; return 1; endfunction
endmodule`)
	top := defScope(t, m, c, "top")
	b := m.newBinder(top)
	defer b.evaluation()()
	value, ok := b.eval(b.bindSelf(parseExprText(t, "give_three()")))
	if !ok || len(b.env.memo) != 1 {
		t.Fatalf("memo seed failed: %v", b.diags())
	}
	it := b.scratch(nil)
	at := parseExprText(t, "C::n")
	l, ok := it.propertyLvalue(at, top.Lookup("C").Symbol.Child.Lookup("n").Symbol, nil)
	if !ok || !it.storeAt(at, l, value) {
		t.Fatalf("static store failed: %v", b.diags())
	}
	it.done()
	if b.env.effects != 1 || len(b.env.memo) != 0 {
		t.Fatal("static store did not invalidate the cached result")
	}
	if _, ok := b.eval(b.bindSelf(parseExprText(t, "make_c()"))); !ok || b.env.effects <= 1 || len(b.env.memo) != 0 {
		t.Fatalf("caller with a static store must remain uncached: ok=%t effects=%d memo=%d %v", ok, b.env.effects, len(b.env.memo), b.diags())
	}
}

// The reference walk checks the recursive invocation at the base case,
// but must not manufacture an unbounded sequence of specializations
// that the conditional never evaluates (LRM 11.4.11, 13.4.3).
func TestRecursiveClassHelperBaseCase(t *testing.T) {
	m, c := model(t, `module top;
  class H; static function int p(); return $urandom(); endfunction static function int one(); return 1; endfunction endclass
  class R #(bit [12:0] i=0);
    static function int f(); return i<=0 ? 1 : i*R#(i-1)::f(); endfunction
    static function int g(); if (i>0) return i*R#(i-1)::g(); else return 1; endfunction
    static function int h(); if (i<=0) return H::one(); return i*R#(i-1)::h()+$clog2(1); endfunction
    static function int negated(); if (!i) return 1; return i*R#(i-1)::negated(); endfunction
    static function int blocked(); if (i==0) begin return 1; end return i*R#(i-1)::blocked(); endfunction
    static function int cases(); case(i) 0: return 1; default: return i*R#(i-1)::cases(); endcase endfunction
    static function int member();
      struct packed { int k; } z; z.k=1;
      if (!i) return z.k; return i*R#(i-1)::member();
    endfunction
    static function int pattern();
      int z[1]='{1};
      if (!i) return z[0]; return i*R#(i-1)::pattern();
    endfunction
    static function int one(); return i+1; endfunction
    static function int helper(); if (!i) return one(); return i*R#(i-1)::helper(); endfunction
    static function int fib(); if (i<=1) return i; return R#(i-1)::fib()+R#(i-2)::fib(); endfunction
    static function int bad(); return i<=0 ? 1 : H::p()+R#(i-1)::bad(); endfunction
  endclass
  function automatic int locals();
    return R#(4)::member()+R#(4)::pattern()+R#(4)::helper();
  endfunction
  function automatic int wrapper();
    return R#(4)::f()+R#(4)::negated()+R#(4)::blocked()+R#(4)::cases();
  endfunction
endmodule`)
	top := defScope(t, m, c, "top")
	for _, fn := range []string{"f", "g", "h", "negated", "blocked", "cases", "member", "pattern", "helper"} {
		for arg, want := range map[string]int64{"0": 1, "4": 24} {
			expr := "R#(" + arg + ")::" + fn + "()"
			got, ds := m.Eval(top, parseExprText(t, expr), nil)
			if n, ok := got.Int64(); !ok || n != want || len(ds) != 0 {
				t.Errorf("%s got %v %v, want %d", expr, got, ds, want)
			}
		}
	}
	got, ds := m.Eval(top, parseExprText(t, "wrapper()"), nil)
	if n, ok := got.Int64(); !ok || n != 96 || len(ds) != 0 {
		t.Errorf("wrapper got %v %v, want 96", got, ds)
	}
	got, ds = m.Eval(top, parseExprText(t, "locals()"), nil)
	if n, ok := got.Int64(); !ok || n != 72 || len(ds) != 0 {
		t.Errorf("locals got %v %v, want 72", got, ds)
	}
	got, ds = m.Eval(top, parseExprText(t, "R#(4)::fib()"), nil)
	if n, ok := got.Int64(); !ok || n != 3 || len(ds) != 0 {
		t.Errorf("fib got %v %v, want 3", got, ds)
	}
	got, ds = m.Eval(top, parseExprText(t, "R#(0)::bad()"), nil)
	if !got.Invalid() || len(ds) == 0 || ds[0].Clause != "13.4.3" {
		t.Errorf("skipped helper got %v %v, want nonconstant call", got, ds)
	}
}

// A recursive helper can change the type selecting another method.
// The skipped specialization still needs its own checks (LRM 8.25, 13.4.3).
func TestRecursiveClassHelperChangesType(t *testing.T) {
	m, c := model(t, `module top;
  class Good; static function int p(); return 3; endfunction endclass
  class Bad; static function int p(); return $urandom(); endfunction endclass
  class R #(type T=Good);
    static function int f();
      if (0) return R#(Bad)::f();
      return T::p();
    endfunction
  endclass
endmodule`)
	got, ds := m.Eval(defScope(t, m, c, "top"), parseExprText(t, "R#(Good)::f()"), nil)
	if !got.Invalid() || len(ds) == 0 || ds[0].Clause != "13.4.3" {
		t.Errorf("skipped specialization got %v %v, want nonconstant call", got, ds)
	}
}

// Both a mutual call and a branching recursion can reach the same
// method with new values long after execution would stop (LRM 13.4.3).
func TestRecursiveClassHelperCycles(t *testing.T) {
	m, c := model(t, `module top;
  class R #(bit [12:0] N=2);
    static function int f(); if (!N) return 1; return N*R#(N-1)::g(); endfunction
    static function int g(); if (!N) return 1; return N*R#(N-1)::f(); endfunction
    static function int tree();
      if (N>4) return 1;
      return R#(N*2)::tree()+R#(N*2+1)::tree();
    endfunction
  endclass
  function automatic int wrapper(); return R#(4)::f(); endfunction
endmodule`)
	top := defScope(t, m, c, "top")
	for _, tc := range []struct {
		expr string
		want int64
	}{
		{"R#(4)::f()", 24}, {"R#(4)::g()", 24}, {"wrapper()", 24},
		{"R#(1)::tree()", 5},
	} {
		got, ds := m.Eval(top, parseExprText(t, tc.expr), nil)
		if n, ok := got.Int64(); !ok || n != tc.want || len(ds) != 0 {
			t.Errorf("%s got %v %v, want %d", tc.expr, got, ds, tc.want)
		}
	}
}

// N changes the array passed by a skipped specialization, even though
// the method and its type arguments are unchanged (LRM 7.6, 13.4.3).
func TestSkippedRecursiveArrayArgument(t *testing.T) {
	for _, tc := range []struct{ params, width, helper string }{
		{"", "1", "H"}, {"#(int W=1)", "W", "H#(1)"},
	} {
		m, c := model(t, `module top;
  class H `+tc.params+`; static function int p(int a[`+tc.width+`]); return 1; endfunction endclass
  class R #(int N=1, int M=1);
    static function int f();
      int z[N];
      if (0) return `+tc.helper+`::p(z);
      if (0) return R#(M,M)::f();
      return 3;
    endfunction
  endclass
endmodule`)
		top := defScope(t, m, c, "top")
		got, ds := m.Eval(top, parseExprText(t, "R#(1,2)::f()"), nil)
		if !got.Invalid() || len(ds) != 1 || ds[0].Clause != "7.6" {
			t.Errorf("%s got %v %v, want incompatible array sizes", tc.helper, got, ds)
		}
		got, ds = m.Eval(top, parseExprText(t, "R#(1,1)::f()"), nil)
		if n, ok := got.Int64(); !ok || n != 3 || len(ds) != 0 {
			t.Errorf("%s got %v %v, want 3", tc.helper, got, ds)
		}
	}
}

// Optional parentheses do not change the selected specialization or
// the meaning of the function's return variable (LRM 13.5.5, 13.4.1).
func TestBareConstantClassMethods(t *testing.T) {
	m, c := model(t, `module top;
 class H #(int N=3);
   static function int h(int a=N, int b=2); h=a+b; return h; endfunction
 endclass
 class J extends H#(9);
   localparam int k=1;
   static function int p(); return k; endfunction
 endclass
 class C #(type T=J);
   static function int f(); return T::h + J::p + J::k; endfunction
   extern static function int g();
 endclass
 function int C::g(); int v=T::h; return v; endfunction
 class R #(int N=0);
   static function int f(); if(N==0) return R#(1-N)::f; return N; endfunction
 endclass
endmodule`)
	top := defScope(t, m, c, "top")
	for _, tc := range []struct {
		expr string
		want int64
	}{
		{"C#(J)::f()", 13}, {"C#(H#(4))::f()", 8}, {"C#(J)::g()", 11}, {"C#(H#(4))::g()", 6},
		{"C#(J)::g", 11}, {"R#(0)::f()", 1},
	} {
		got, ds := m.Eval(top, parseExprText(t, tc.expr), nil)
		if n, ok := got.Int64(); !ok || n != tc.want || len(ds) != 0 {
			t.Errorf("%s got %v %v, want %d", tc.expr, got, ds, tc.want)
		}
	}
}

// A skipped bare method still has to be a legal constant function call
// (LRM 13.4.3, 13.5.5). A valid helper alongside it must not hide errors.
func TestSkippedBareConstantClassMethods(t *testing.T) {
	for _, tc := range []struct{ method, clause string }{
		{`static function int p(); return $fopen("test.txt"); endfunction`, "13.4.3"},
		{"static function int p(int x); return x; endfunction", "13.5.3"},
		{"local static function int p(); return 4; endfunction", "8.18"},
		{"function int p(); return 4; endfunction", "8.23"},
		{"static function void p(); endfunction", "13.4.1"},
		{"static function string p(); return \"abc\"; endfunction", "6.22.4"},
		{"", "8.23"},
	} {
		source := `module top;
 class J;
  static function int h(); return 3; endfunction
  ` + tc.method + `
 endclass
 class C #(type T=J);
  static function int f(); if(0) return T::p; return T::h; endfunction
  extern static function int g();
 endclass
 function int C::g(); if(0) return T::p; return T::h; endfunction
endmodule`
		for _, qualifier := range []string{"J", "T"} {
			if tc.method == "" && qualifier == "J" {
				continue
			}
			m, c := model(t, strings.ReplaceAll(source, "T::", qualifier+"::"))
			top := defScope(t, m, c, "top")
			for _, expr := range []string{"C#(J)::f()", "C#(J)::g()"} {
				got, ds := m.Eval(top, parseExprText(t, expr), nil)
				if !got.Invalid() || len(ds) == 0 || ds[0].Clause != tc.clause {
					t.Errorf("%s:: in %s %v got %v %v, want error citing %s", qualifier, expr, tc, got, ds, tc.clause)
				}
			}
		}
	}
}

// Selecting from a method result requires an explicit argument list,
// unlike selecting from an ordinary class parameter (LRM 13.4.1).
func TestBareMethodSelect(t *testing.T) {
	for _, tc := range []struct {
		expr string
		want int64
	}{
		{"T::h[0]", -1}, {"T::h[1:0]", -1}, {"T::h[0+:2]", -1}, {"T::p.k", -1},
		{"T::h()[0]", 1}, {"T::h()[1:0]", 3}, {"T::h()[0+:2]", 3}, {"T::p().k", 3},
		{"J::v[0]", 1}, {"J::v[1:0]", 3},
	} {
		for _, qualifier := range []string{"T", "J"} {
			expr := strings.ReplaceAll(tc.expr, "T::", qualifier+"::")
			m, c := model(t, `module top;
  class J;
    localparam int v=3;
    typedef struct packed {int k;} S;
    static function int h(); return 3; endfunction
    static function S p(); return '{k:3}; endfunction
  endclass
  class C #(type T=J);
    static function int f(); return `+expr+`; endfunction
    extern static function int g();
  endclass
  function int C::g(); if(0) return `+expr+`; return 3; endfunction
endmodule`)
			top := defScope(t, m, c, "top")
			for _, fn := range []string{"f", "g"} {
				got, ds := m.Eval(top, parseExprText(t, "C#(J)::"+fn+"()"), nil)
				if tc.want < 0 {
					if !got.Invalid() || len(ds) == 0 || ds[0].Clause != "13.4.1" {
						t.Errorf("%s in %s got %v %v, want 13.4.1", expr, fn, got, ds)
					}
					continue
				}
				want := tc.want
				if fn == "g" {
					want = 3
				}
				if n, ok := got.Int64(); !ok || n != want || len(ds) != 0 {
					t.Errorf("%s in %s got %v %v, want %d", expr, fn, got, ds, want)
				}
			}
		}
	}
}

// A class constant selected through T keeps its declaring specialization
// in both inline and out-of-block methods (LRM 8.23, 8.25, 13.4.3).
func TestClassTypeParameterConstants(t *testing.T) {
	m, c := model(t, `module top;
 class H #(int N=3);
   localparam logic signed [N-1:0] mask=-1;
   localparam logic [3:0] data=4'b10xz;
   typedef enum int {first=N+2, second} code_t;
   code_t code;
 endclass
 class J extends H#(9); endclass
 class K extends J; localparam int second=23; endclass
 class C #(type T=J);
   static function int f();
     if (T::mask < 0 && T::data === 4'b10xz) return $bits(T::mask);
     return 0;
   endfunction
   extern static function int g();
 endclass
 function int C::g(); return T::N + T::second; endfunction
endmodule`)
	top := defScope(t, m, c, "top")
	for _, tc := range []struct {
		expr string
		want int64
	}{
		{"C#()::f()", 9}, {"C#(H#(4))::f()", 4},
		{"C#()::g()", 21}, {"C#(H#(4))::g()", 11}, {"C#(K)::g()", 32},
	} {
		got, ds := m.Eval(top, parseExprText(t, tc.expr), nil)
		if n, ok := got.Int64(); !ok || n != tc.want || len(ds) != 0 {
			t.Errorf("%s got %v %v, want %d", tc.expr, got, ds, tc.want)
		}
	}
}

// A default supplying a constant cannot stand in for an invalid actual
// or make a circular reference evaluable (LRM 8.23, 8.25, 13.4.3).
func TestInvalidClassTypeParameterConstants(t *testing.T) {
	m, c := model(t, `module top;
 class J; localparam int h=7; endclass
 class C #(type T=J);
   static function int f(); return T::h; endfunction
 endclass
 class Missing; endclass
 class Property; static int h=5; endclass
 class Cycle; localparam int h=C#(Cycle)::f(); endclass
endmodule`)
	top := defScope(t, m, c, "top")
	for _, typ := range []string{"int", "Missing", "Property", "Cycle"} {
		expr := "C#(" + typ + ")::f()"
		if got, ds := m.Eval(top, parseExprText(t, expr), nil); !got.Invalid() {
			t.Errorf("%s got %v %v, want no value", expr, got, ds)
		}
	}
}

// A parameter read counts at the original constant function invocation
// (LRM 13.4.3). Evaluate the later call first so a cached result cannot
// make the earlier one legal.
func TestClassConstantInvocationOrder(t *testing.T) {
	for _, call := range []string{"C#(D)::f()", "C#(D)::g()", "C#(D)::f", "C#(D)::arg()", "wrap()", "`GET"} {
		m, c := model(t, "`define GET C#(D)::f()\n"+`module top;
 class J; localparam int h=3; endclass
 class C #(type T=J);
   static function int f(); return T::h; endfunction
   static function int arg(int v=T::h); return v; endfunction
   extern static function int g();
 endclass
 function int C::g(); return f(); endfunction
 class D;
   localparam int early=`+call+`;
   localparam int h=7;
   localparam int late=`+call+`;
 endclass
 function int wrap(); return C#(D)::f(); endfunction
endmodule`)
		top := defScope(t, m, c, "top")
		env := &Env{}
		got, ds := m.Eval(top, parseExprText(t, "D::late"), env)
		if n, ok := got.Int64(); !ok || n != 7 || len(ds) != 0 {
			t.Errorf("late %s got %v %v, want 7", call, got, ds)
		}
		got, ds = m.Eval(top, parseExprText(t, "D::early"), env)
		if !got.Invalid() || len(ds) != 1 || ds[0].Clause != "13.4.3" {
			t.Errorf("early %s got %v %v, want 13.4.3", call, got, ds)
		}
	}
}

// Only evaluated parameter reads depend on declaration order at the
// original invocation (LRM 13.4.3).
func TestClassConstantNotRead(t *testing.T) {
	m, c := model(t, `module top;
 class J; localparam int h=3; endclass
 class C #(type T=J);
   static function int f(int v=T::h);
     if (0) return T::h;
     return $bits(T::h)+v;
   endfunction
 endclass
 class D;
   localparam int early=C#(D)::f(1);
   localparam int h=7;
 endclass
endmodule`)
	top := defScope(t, m, c, "top")
	got, ds := m.Eval(top, parseExprText(t, "D::early"), nil)
	if n, ok := got.Int64(); !ok || n != 33 || len(ds) != 0 {
		t.Errorf("got %v %v, want 33", got, ds)
	}
}
