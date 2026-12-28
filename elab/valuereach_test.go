package elab

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

// refReaches are the ways to reach f, which takes a "ref logic [N-1:0]", with N
// declared as D and given as I. Each calls it with a logic [2:0].
var refReaches = []struct{ name, src string }{
	{"handle", "class c #(int N = D); BODY endclass module m; logic [2:0] v; c #(I) h = new; initial h.f(v); endmodule"},
	{"typedef handle", "class c #(int N = D); BODY endclass typedef c #(I) ct; module m; logic [2:0] v; ct h = new; initial h.f(v); endmodule"},
	{"handle in handle", "class c #(int N = D); BODY endclass class w; c #(I) h = new; endclass module m; logic [2:0] v; w o = new; initial o.h.f(v); endmodule"},
	{"handle array", "class c #(int N = D); BODY endclass module m; logic [2:0] v; c #(I) h [2]; initial h[1].f(v); endmodule"},
	{"inherited", "class c #(int N = D); BODY endclass class e #(int K = D) extends c #(K); endclass module m; logic [2:0] v; e #(I) h = new; initial h.f(v); endmodule"},
	{"super", "class c #(int N = D); BODY endclass class e #(int K = D) extends c #(K); function void g(); logic [2:0] v; super.f(v); f(v); this.f(v); endfunction endclass module m; e #(I) h = new; endmodule"},
	{"scope", "class c #(int N = D); static BODY endclass module m; logic [2:0] v; initial c #(I)::f(v); endmodule"},
	{"package scope", "package p; class c #(int N = D); static BODY endclass endpackage module m; logic [2:0] v; initial p::c #(I)::f(v); endmodule"},
	{"package import", "package p; class c #(int N = D); static BODY endclass endpackage module m; import p::*; logic [2:0] v; initial c #(I)::f(v); endmodule"},
	{"typedef scope", "class c #(int N = D); static BODY endclass module m; typedef c #(I) t; logic [2:0] v; initial t::f(v); endmodule"},
	{"own method", "class c #(int N = D); BODY function void g(); logic [2:0] v; f(v); endfunction endclass module m; c #(I) h = new; endmodule"},
	{"out of block", "class c #(int N = D); BODY extern function void g(); endclass function void c::g(); logic [2:0] v; f(v); endfunction module m; c #(I) h = new; endmodule"},
	{"extern method", "class c #(int N = D); extern function automatic void f(ref logic [N-1:0] x); endclass function automatic void c::f(ref logic [N-1:0] x); endfunction module m; logic [2:0] v; c #(I) h = new; initial h.f(v); endmodule"},
	{"nested class", "class o #(int N = D); class c; BODY endclass endclass module m; logic [2:0] v; o #(I)::c h = new; initial h.f(v); endmodule"},
	{"class in module", "module s #(int N = D); class c; BODY endclass c h = new; logic [2:0] v; initial h.f(v); endmodule module m; s #(I) u(); endmodule"},
	{"handle in module", "class c #(int N = D); BODY endclass module s #(int K = D); c #(K) h = new; logic [2:0] v; initial h.f(v); endmodule module m; s #(I) u(); endmodule"},
	{"scope in module", "class c #(int N = D); static BODY endclass module s #(int K = D); logic [2:0] v; initial c #(K)::f(v); endmodule module m; s #(I) u(); endmodule"},
	{"type parameter", "class c #(type T = logic [D-1:0]); localparam int N = $bits(T); function automatic void f(ref T x); endfunction endclass module m; logic [2:0] v; c #(logic [I-1:0]) h = new; initial h.f(v); endmodule"},
	{"instance", "module s #(int N = D); BODY endmodule module m; logic [2:0] v; s #(I) u(); initial u.f(v); endmodule"},
	{"deep instance", "module s #(int N = D); BODY endmodule module q #(int K = D); s #(K) i(); endmodule module m; logic [2:0] v; q #(I) u(); initial u.i.f(v); endmodule"},
	{"defparam", "module s #(int N = D); BODY endmodule module m; logic [2:0] v; s u(); defparam u.N = I; initial u.f(v); endmodule"},
	{"array of instances", "module s #(int N = D); BODY endmodule module m; logic [2:0] v; s #(I) u[2](); initial u[1].f(v); endmodule"},
	{"interface instance", "interface s #(int N = D); BODY endinterface module m; logic [2:0] v; s #(I) u(); initial u.f(v); endmodule"},
	{"interface port", "interface s #(int N = D); BODY endinterface module q (s p); logic [2:0] v; initial p.f(v); endmodule module m; s #(I) u(); q w(u); endmodule"},
	{"modport", "interface s #(int N = D); BODY modport mp (import f); endinterface module q (s.mp p); logic [2:0] v; initial p.f(v); endmodule module m; s #(I) u(); q w(u); endmodule"},
	{"generic port", "interface s #(int N = D); BODY endinterface module q (interface p); logic [2:0] v; initial p.f(v); endmodule module m; s #(I) u(); q w(u); endmodule"},
	{"virtual interface", "interface s #(int N = D); BODY endinterface module m; logic [2:0] v; virtual s #(I) p; initial p.f(v); endmodule"},
	{"outer function", "module o #(int N = D); BODY module s; logic [2:0] v; initial f(v); endmodule s u(); endmodule module m; o #(I) u(); endmodule"},
	{"upward name", "module s; logic [2:0] v; initial f(v); endmodule module o #(int N = D); BODY s u(); endmodule module m; o #(I) u(); endmodule"},
	{"upward path", "module s; logic [2:0] v; initial o.f(v); endmodule module o #(int N = D); BODY s u(); endmodule module m; o #(I) u(); endmodule"},
	{"generate block", "module s #(int K = D); if (1) begin : g localparam int N = K; BODY end logic [2:0] v; initial g.f(v); endmodule module m; s #(I) u(); endmodule"},
	{"generate loop", "module m; for (genvar N = 1; N < I+1; N++) begin : g BODY end logic [2:0] v; initial g[I].f(v); endmodule"},
	{"package function", "package p; localparam int N = I; BODY endpackage module m; logic [2:0] v; initial p::f(v); endmodule"},
	{"import", "package p; localparam int N = I; BODY endpackage module m; import p::*; logic [2:0] v; initial f(v); endmodule"},
}

// The type of a ref formal is that of the specialization or instance the
// subroutine is reached through (LRM 13.5.2, 8.25, 23.10), whatever the
// default's is.
func TestRefArgumentsOfWhatIsReached(t *testing.T) {
	given := regexp.MustCompile(`\bI\b`)
	for _, r := range refReaches {
		for _, sub := range []string{
			"function automatic void f(ref logic [N-1:0] x); x = '0; endfunction",
			"task automatic f(ref logic [N-1:0] x); x = '0; endtask",
		} {
			for _, v := range [][2]int{{1, 3}, {3, 3}, {3, 2}, {4, 2}, {2, 4}} {
				src := strings.NewReplacer("BODY", sub, "= D", fmt.Sprint("= ", v[0]), "[D-", fmt.Sprint("[", v[0], "-")).Replace(r.src)
				if strings.HasPrefix(sub, "task") { // only a task calls a task
					src = strings.NewReplacer("function void g(); logic [2:0] v; super.f(v); f(v); this.f(v); endfunction", "task g(); logic [2:0] v; super.f(v); f(v); this.f(v); endtask",
						"extern function void g()", "extern task g()", "function void c::g(); logic [2:0] v; f(v); endfunction", "task c::g(); logic [2:0] v; f(v); endtask",
						"function void g(); logic [2:0] v; f(v); endfunction", "task g(); logic [2:0] v; f(v); endtask").Replace(src)
				}
				src = given.ReplaceAllString(src, fmt.Sprint(v[1]))
				ds := judged(t, src, false)
				wrong := v[1] != 3 && r.name != "upward name" // see the roadmap
				if (len(ds) > 0) != wrong || wrong && ds[0].Clause != "13.5.2" {
					t.Errorf("%s, %d given %d: wrong is %v, got %v\n%s", r.name, v[0], v[1], wrong, ds, src)
				}
			}
		}
	}
}

// How wide a stream and the other side of its assignment are (LRM 11.4.14.1,
// 11.4.14.3).
func TestStreamWidths(t *testing.T) {
	const decls = "typedef struct {int a; byte b;} us_t; typedef union {int a; byte b;} un_t; class k; int a; endclass " +
		"module s #(int N = 7) (); logic [6:0] v; logic [2:0] w; logic [63:0] l; byte q[$]; byte da[]; int ua[3]; int a, b, c; string s; us_t us; un_t un; k h; wire [6:0] n; CODE endmodule module m; s u(); endmodule"
	for _, tc := range []struct {
		code string
		bad  bool
	}{
		// The examples of LRM 11.4.14.3.
		{"initial {>>{a, b, c}} = 23'b1;", true},
		{"initial {>>{a, b, c}} = 96'b1;", false},
		{"initial {>>{a, b, c}} = 100'b11111;", false},
		{"int j = {>>{a, b, c}};", true},
		{"bit [96:1] y = {>>{a, b, c}};", false},
		{"bit [99:0] d = {>>{a, b, c}};", false},

		{"initial {>>{v}} = w;", true},
		{"initial {<<{v}} = w;", true},
		{"initial {<<{w}} = v;", false},
		{"assign {>>{n}} = w;", true},
		{"assign {>>{n}} = l;", false},
		{"wire [2:0] z = {>>{v}};", true},
		{"initial {>>{ua}} = a;", true},
		{"initial {>>{v}} = ua;", false},
		{"initial {>>{l}} = us;", true},
		{"initial {>>{a}} = us;", false},
		{"initial {>>{l}} = un;", true},
		{"initial {>>{a}} = un;", false},
		{"initial a = {>>{us}};", true},
		{"initial ua = {>>{l}};", false},
		{"initial ua = {>>{l, l}};", true},

		// A stream as the source of a stream: more bits than needed are allowed.
		{"initial {>>{ua}} = {<<{a, b}};", true},
		{"initial {>>{ua}} = {<<{a, b, c}};", false},
		{"initial {>>{a}} = {<<{a, b, c}};", false},
		{"initial {>>{l, {<<{v}}}} = l;", true},
		{"initial {>>{a, {<<{v}}}} = l;", false},

		// No size is known of these.
		{"initial {>>{q}} = w;", false},
		{"initial {>>{da}} = w;", false},
		{"initial {>>{q, l}} = w;", false},
		{"initial {>>{l}} = q;", false},
		{"initial {>>{l}} = s;", false},
		{"initial {>>{l}} = {>>{da}};", false},
		{"initial {>>{l with [0:3]}} = w;", false},
		{"initial a = {>>{q}};", false},
		{"initial {>>{h}} = w;", false},

		// What a constant condition rules out is not evaluated.
		{"initial if (0) {>>{l}} = a;", false},
		{"initial if (1) {>>{l}} = a;", true},
		{"initial if (N == 3) {>>{l}} = a;", false},
		{"initial if (N == 7) {>>{l}} = a;", true},
		{"initial if (N == 3) c = 1; else {>>{l}} = a;", true},
		{"initial if (N == 7) c = 1; else if (c == 1) {>>{l}} = a;", false},
		{"initial if (c == 3) {>>{l}} = a;", true},
		{"initial case (N) 3: {>>{l}} = a; endcase", false},
		{"initial case (c) 3: {>>{l}} = a; endcase", true},
		{"if (N == 3) initial {>>{l}} = a;", false},
		{"if (N == 7) initial {>>{l}} = a;", true},
		{"for (genvar i = 0; i < 0; i++) begin initial {>>{l}} = a; end", false},
	} {
		src := strings.Replace(decls, "CODE", tc.code, 1)
		ds := judged(t, src, false)
		clause := "11.4.14"
		if strings.Contains(tc.code, "}} = ") {
			clause = "11.4.14.3" // the stream is the target
		}
		if want := map[bool]int{true: 1}[tc.bad]; len(ds) != want || tc.bad && ds[0].Clause != clause {
			t.Errorf("%s: wrong is %v, got %v", tc.code, tc.bad, ds)
		}
	}
}

// Other places whose sizes only a specialization, or what holds the type, gives.
func TestValuesOfTypesReachedElsewhere(t *testing.T) {
	for _, tc := range []struct{ src, clause string }{
		{"class c #(int N = 5); typedef union packed {logic [N-1:0] a; logic [4:0] b;} u_t; endclass module m; c#(3)::u_t x; endmodule", "7.3.1"},
		{"class c #(int N = 3); typedef union packed {logic [N-1:0] a; logic [4:0] b;} u_t; endclass module m; c#(5)::u_t x; endmodule", ""},
		{"class c #(int N = 3); int b [2] = '{1, 2, 3}; endclass module m; endmodule", "10.9"},
		{"class c #(int N = 3); int b [N] = '{1, 2}; endclass module m; endmodule", ""},
		{"class c #(int N = 3); extern function void f(); endclass function void c::f(); int e [2]; e = '{1, 2, 3}; endfunction module m; endmodule", "10.9"},
		{"class c #(int N = 3); extern function void f(); endclass function void c::f(); int e [N]; e = '{1, 2}; endfunction module m; endmodule", ""},
		{"class c #(int N = 3); extern function void f(); endclass function void c::f(); int e [N]; e = '{1, 2, 3}; endfunction module m; c #(3) a; c #(2) b; c #(2) d; endmodule", "10.9"},
		// A member is not the variable of the same name around it.
		{"module s #(int N = 2) (); int a [N]; struct {int a [N+1] = '{1, 2, 3};} x; endmodule module m; s u(); s #(2) v(); endmodule", ""},
		{"module s #(int N = 2) (); int a [N+1]; struct {int a [N] = '{1, 2, 3};} x; endmodule module m; s u(); endmodule", "10.9"},
	} {
		ds := judged(t, tc.src, false)
		if want := min(len(tc.clause), 1); len(ds) != want || want == 1 && ds[0].Clause != tc.clause {
			t.Errorf("want LRM %q, got %v\n%s", tc.clause, ds, tc.src)
		}
	}
}

// refCallers are the places a call can be in, CALL. SIZE is what sizes a class
// that passes a variable as wide as its parameter.
var refCallers = []struct{ name, src string }{
	{"initial", "initial begin CALL end "},
	{"function", "function automatic void k(); CALL endfunction "},
	{"class", "class d; function void f(); CALL endfunction endclass d y = new; "},
	{"spec", "class d #(int M=1); function void f(); CALL endfunction endclass d #(3) y = new; "},
	{"spec M", "class d #(int M=1); localparam int R = M; function void f(); logic [M-1:0] q; g(q); endfunction endclass d #(SIZE) y = new; "},
	{"spec T", "class d #(type T=int); function void f(); T q; g(q); endfunction endclass d #(logic [SIZE-1:0]) y = new; "},
	{"spec oob", "class d #(int M=1); extern function void f(); endclass function void d::f(); CALL endfunction d #(3) y = new; "},
	{"oob", "class d; extern function void f(); endclass function void d::f(); CALL endfunction d y = new; "},
	{"spec task", "class d #(int M=1); task f(); CALL endtask endclass d #(3) y = new; "},
	{"class in spec", "class o #(int M=1); class d; function void f(); CALL endfunction endclass d y; endclass o #(3) z = new; "},
	{"spec in class", "class o; class d #(int M=1); function void f(); CALL endfunction endclass d #(3) y; endclass o z = new; "},
	{"spec in spec", "class o #(int L=1); class d #(int M=1); function void f(); CALL endfunction endclass d #(L) y; endclass o #(3) z = new; "},
	{"derived spec", "class b #(int L=1); function void f(); CALL endfunction endclass class d #(int M=1) extends b #(M); endclass d #(3) y = new; "},
	{"typedef spec", "class d #(int M=1); function void f(); CALL endfunction endclass typedef d #(3) t; t y = new; "},
	{"block", "if (1) begin : bl initial begin CALL end end "},
	{"spec in block", "if (1) begin : bl class d #(int M=1); function void f(); CALL endfunction endclass d #(3) y = new; end "},
	{"loop", "for (genvar i = 0; i < 2; i++) begin : bl class d #(int M=1); function void f(); CALL endfunction endclass d #(i) y = new; end "},
	{"nested module", "module nn; initial begin CALL end endmodule nn nu(); "},
	{"spec in nested", "module nn; class d #(int M=1); function void f(); CALL endfunction endclass d #(3) y = new; endmodule nn nu(); "},
	{"nested with block", "module nn #(int H=7); if (H == 7) begin : c1 class d #(int M=H); function void f(); CALL endfunction endclass d y = new; d #(2) y2 = new; end endmodule nn nu(); "},
	{"nested twice", "module n2; module nn; class d #(int M=1); function void f(); CALL endfunction endclass d #(3) y = new; endmodule nn nu(); endmodule n2 nz(); "},
}

// refAround are the places, around the call or named by it, of a g that takes a
// "ref logic" as wide as a parameter declared as D and given as I, with the path
// it is called by.
var refAround = []struct{ name, src, path string }{
	{"module", "module s #(int N=D); function automatic void g(ref logic [N-1:0] v); endfunction ITEMS endmodule module m; s #(I) u(); endmodule", ""},
	{"top", "module m #(int N=I); function automatic void g(ref logic [N-1:0] v); endfunction ITEMS endmodule", ""},
	{"interface", "interface s #(int N=D); function automatic void g(ref logic [N-1:0] v); endfunction ITEMS endinterface module m; s #(I) u(); endmodule", ""},
	{"localparam", "module s #(int N=D); localparam int L2 = N; function automatic void g(ref logic [L2-1:0] v); endfunction ITEMS endmodule module m; s #(I) u(); endmodule", ""},
	{"typedef", "module s #(int N=D); typedef logic [N-1:0] w_t; function automatic void g(ref w_t v); endfunction ITEMS endmodule module m; s #(I) u(); endmodule", ""},
	{"type", "module s #(type T=logic [D-1:0]); function automatic void g(ref T v); endfunction ITEMS endmodule module m; s #(logic [I-1:0]) u(); endmodule", ""},
	{"if", "module s #(int N=D); if (N > 0) begin : a1 function automatic void g(ref logic [N-1:0] v); endfunction ITEMS end endmodule module m; s #(I) u(); endmodule", ""},
	{"loop", "module s #(int K=D); for (genvar N = K; N < K+1; N++) begin : a1 function automatic void g(ref logic [N-1:0] v); endfunction ITEMS end endmodule module m; s #(I) u(); endmodule", ""},
	{"loop2", "module m; for (genvar N = I; N < I+1; N++) begin : a1 function automatic void g(ref logic [N-1:0] v); endfunction ITEMS end endmodule", ""},
	{"generic class pkg", "package p; parameter int N=I; function automatic void g(ref logic [N-1:0] v); endfunction endpackage module m; import p::*; ITEMS endmodule", ""},
	{"by inst", "module x #(int V=D); function automatic void g(ref logic [V-1:0] v); endfunction endmodule module s #(int N=D); x #(N) j(); ITEMS endmodule module m; s #(I) u(); endmodule", "j."},
	{"by iface", "interface x #(int V=D); function automatic void g(ref logic [V-1:0] v); endfunction endinterface module s #(int N=D); x #(N) j(); ITEMS endmodule module m; s #(I) u(); endmodule", "j."},
	{"by iface arr", "interface x #(int V=D); function automatic void g(ref logic [V-1:0] v); endfunction endinterface module s #(int N=D); x #(N) j[2](); ITEMS endmodule module m; s #(I) u(); endmodule", "j[1]."},
	{"by port", "interface x #(int V=D); function automatic void g(ref logic [V-1:0] v); endfunction endinterface module s #(int N=D) (x p); ITEMS endmodule module m; x #(I) j(); s #(I) u(j); endmodule", "p."},
	{"by vif", "interface x #(int V=D); function automatic void g(ref logic [V-1:0] v); endfunction endinterface module s #(int N=D); virtual x #(N) p; ITEMS endmodule module m; s #(I) u(); endmodule", "p."},
	{"by vif in pkg class", "interface x #(int V=D); function automatic void g(ref logic [V-1:0] v); endfunction endinterface package p; class w #(int K=D); virtual x #(K) p; endclass endpackage module s #(int N=D); p::w #(N) h; ITEMS endmodule module m; s #(I) u(); endmodule", "h.p."},
	{"by handle", "class x #(int V=D); function automatic void g(ref logic [V-1:0] v); endfunction endclass module s #(int N=D); x #(N) h; ITEMS endmodule module m; s #(I) u(); endmodule", "h."},
	{"by scope", "class x #(int V=D); static function automatic void g(ref logic [V-1:0] v); endfunction endclass module s #(int N=D); ITEMS endmodule module m; s #(I) u(); endmodule", "x #(N)::"},
	{"by self path", "module s #(int N=D); localparam int V=N; function automatic void g(ref logic [V-1:0] v); endfunction ITEMS endmodule module m; s #(I) u(); endmodule", "s."},
	{"by block path", "module s #(int N=D); if (1) begin : b1 localparam int V=N; function automatic void g(ref logic [V-1:0] v); endfunction end ITEMS endmodule module m; s #(I) u(); endmodule", "b1."},
	{"by root path", "module s #(int N=D); localparam int V=N; function automatic void g(ref logic [V-1:0] v); endfunction ITEMS endmodule module m; s #(I) u(); endmodule", "$root.m.u."},
}

// A ref formal is as wide as the instance around the call, or the one its path
// reaches, makes it (LRM 13.5.2, 23.6, 23.10), whatever classes, blocks and
// modules are between the two: a specialization of a class declared in a module
// is one of each instance of it (LRM 8.25).
func TestRefArgumentsFromEveryPlace(t *testing.T) {
	given := regexp.MustCompile(`\bI\b`)
	for _, a := range refAround {
		for _, c := range refCallers {
			if a.name == "interface" && strings.Contains(c.src, "module") {
				continue // an interface holds no module
			}
			if a.path != "" && (strings.Contains(c.src, "[M-1:0]") || strings.Contains(c.src, "type T")) {
				continue // these call g by its name
			}
			for _, v := range [][2]int{{1, 4}, {4, 3}, {2, 3}} {
				items := strings.NewReplacer("CALL", "logic [3:0] q; "+a.path+"g(q);", "SIZE", "4").Replace(c.src)
				src := strings.NewReplacer("ITEMS", items, "=D)", fmt.Sprint("=", v[0], ")"), "[D-", fmt.Sprint("[", v[0], "-")).Replace(a.src)
				src = given.ReplaceAllString(src, fmt.Sprint(v[1]))
				ds := judged(t, src, false)
				if wrong := v[1] != 4; (len(ds) > 0) != wrong || wrong && ds[0].Clause != "13.5.2" {
					t.Errorf("%s in %s, %d given %d: wrong is %v, got %v\n%s", c.name, a.name, v[0], v[1], wrong, ds, src)
				}
			}
		}
	}
}

// Two instances with one specialization of a class each have a path of their own
// to follow from its body (LRM 23.6).
func TestRefArgumentsOfTwoInstances(t *testing.T) {
	const src = "interface x #(int V = 1); function automatic void g(ref logic [V-1:0] v); endfunction endinterface " +
		"module s #(int N = 1); x #(N) j(); class d #(int M = 1); function void f(); logic [3:0] q; j.g(q); endfunction endclass d #(3) y; endmodule "
	for insts, want := range map[string]int{"s #(4) u(); s #(4) w();": 0, "s #(4) u(); s #(3) w();": 1, "s #(3) u(); s #(4) w();": 1, "s #(3) u(); s #(3) w();": 1} {
		if ds := judged(t, src+"module m; "+insts+" endmodule", false); len(ds) != want {
			t.Errorf("%s: want %d, got %v", insts, want, ds)
		}
	}
}
