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
