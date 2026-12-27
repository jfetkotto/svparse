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
		if want := map[bool]int{true: 1}[tc.bad]; len(ds) != want || tc.bad && ds[0].Clause != "11.4.14.3" {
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
