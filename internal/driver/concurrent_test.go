package driver

import (
	"context"
	"fmt"
	"runtime/pprof"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/elab"
	"github.com/jfetkotto/svparse/v2/lint"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/sema"
)

// concurrentSource has what the model works out lazily: recursive classes,
// classes whose bases are named through typedefs or form a cycle,
// parameterized classes specialized by modules, virtual interfaces with
// parameters, typedefs of structs and enums, package parameters, constant
// functions with compound assignments, array methods, defaults, upward and
// member names, module parameter defaults kept for the model (one of them
// circular), struct type overrides, whose fingerprints the structs keep, and
// an interface port with a generate block, which the lint lanes bind through
// their forks of the instance's and the interface's environments, a
// modport expression port read through its modport, and interfaces that
// elaboration never made (an array whose size is not constant, the port of
// an instance that instantiates itself), whose environments the look-ahead
// works out (one with a member typed through a hierarchical name, which
// binds with the hierarchy elaboration gave it while building), and class
// parameter overrides, good and bad, checked as
// they are made, and members of specializations that lead through others of
// their class, some back to themselves, some to an end, and one further than
// is followed, which the model remembers, and classes that name members of
// others with their own parameters, those of a base and those of the module,
// classes that differ only in the values of a virtual interface, and a class and
// an interface that name each other, also through a modport expression.
func concurrentSource(n int) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, `package p%[1]d;
  typedef class node;
  typedef struct { node n; int v; } link_t;
  class node; link_t next; node self; function int f(int a = 1); return a; endfunction endclass
  class sub extends node; endclass
  typedef class cyc_b; typedef cyc_b cyc_t; class cyc_a extends cyc_t; int w; endclass class cyc_b extends cyc_a; endclass
  typedef node node_t; class via extends node_t; endclass
  function automatic int cyc(cyc_a a, via v, node n); n = 1 ? v : n; return a.w + (n == null); endfunction
  class box #(type T = node, int K = 1); T v; node keep = v; logic [K-1:0] k = '1; function T get(); return v; endfunction endclass
  class bits_base #(int K = 1); protected typedef bit [K-1:0] vec; endclass
  class outer_bits #(int K = 1);
    local typedef bit [K-1:0] vec;
    extern static function int width(int extra = 1);
    class nested #(type T = outer_bits #(K)); typedef T::vec V; endclass
  endclass
  function int outer_bits::width(int extra); return K + extra; endfunction
  class via_type #(type T = outer_bits #(9)); static function int width(); return T::width(); endfunction endclass
  class bits_derived extends bits_base #(7); endclass
  class bits_alias #(type T = bits_derived) extends T; typedef T::vec V; endclass
  class nil; logic [7:0] v; endclass class cons #(type T = nil); static T t; typedef logic [$bits(t.v):0] D; D v; endclass
  class down #(int i = 0); static function int f(); if (i <= 0) return 1; return $bits(down #(i-1)::A) + 1; endfunction localparam int F = f(); typedef logic [F-1:0] A; A v; endclass
  class thr #(int n = 1, type T = logic [n:0]) extends box #(T, n); static down #(n) h; localparam int V = $bits(h.v) + $bits(v); class in #(int j = n); localparam int W = V + j; endclass localparam int U = thr #(n + 1)::in #(V)::W; static function T g(T a); return a; endfunction endclass
  class vw #(type V = virtual ifc%[1]d, int n = 1); V v; typedef enum { VA = n, VB = 7 } ve; ve e; localparam int B = $bits(v.s); class in; localparam int S = $bits(v.s) + B; endclass localparam int L = n > 3 ? B : vw #(V, n + 1)::in::S; endclass
  typedef enum logic [2:0] { A%[1]d, B%[1]d, C%[1]d = B%[1]d + 2 } e_t;
  typedef struct packed { e_t e; logic [7:0] d; } s_t;
  function automatic int sum(int k); int t = 0; for (int i = 0; i < k; i++) t += i; return t; endfunction
  function automatic logic [3:0] sized(logic [sum(4)-1:0] a); return a[3:0]; endfunction
  function automatic e_t pick(input s_t v, input logic [sum(2):0] k, input nope_t j); return v.e; endfunction
  function automatic logic [loop(1):0] loop(int n); return n; endfunction
  localparam int N = sum(8);
  function automatic int sel(logic [3:0] a); case (a + 4'h1) A%[1]d: return 1; 5'd16: a = 14; nope(1): return 2; endcase
    case (a + 4'h1) inside [4'd9:7'd15]: return 5 + ((a + 4'h2) inside {6'd16, 5'd3}); default: return 1; endcase endfunction
  typedef logic [sel(15)-1:0] sel_t; localparam sel_t SL = '1;
  localparam type LT%[1]d = box #(logic [3:0]); localparam type LS%[1]d = struct packed { LS%[1]d q; logic r; };
  localparam type LU%[1]d = LT%[1]d;
  localparam s_t T [2] = '{default: '{e: B%[1]d, d: 8'h5}};
  localparam int C1 = C2 + 1;
  localparam int C2 = C1 + 1;
  typedef missing_t [3:0] bad_t;
  typedef struct packed { logic [nope:0] x; bad_t y; } worse_t;
  typedef enum { E0%[1]d = nothing, E1%[1]d = E0%[1]d } oops_t;
endpackage
interface ifc%[1]d #(parameter int IW = 2, parameter type IT = logic) (); typedef logic [IW-1:0] w_t; w_t s; IT t; logic [$bits(top.w)-1:0] hs; modport mx (input .lo(s[IW-1:1])); endinterface
module mx%[1]d (ifc%[1]d.mx port); logic [3:0] y; assign y = port.lo; endmodule
module mi%[1]d #(parameter int G = 2) (ifc%[1]d port);
  logic [7:0] r;
  for (genvar g = 0; g < G; g++) begin : gen
    logic signed [3:0] k;
    always_comb r = port.s + k + g;
  end
endmodule
module rc%[1]d (ifc%[1]d port); logic [7:0] v; assign v = port.s; rc%[1]d r (.port(port)); endmodule
module bit_child%[1]d #(parameter int W = 2); logic [W-1:0] d; endmodule
module m%[1]d import p%[1]d::*; #(parameter int W = N, parameter type X = s_t) (input logic [W-1:0] a, output s_t o);
  bit_child%[1]d #(5) bits_child();
  bits_alias #(bits_derived)::V v_bits;
  outer_bits #(9)::nested #()::V v_nested;
  localparam int TYPE_BITS = via_type #(outer_bits #(7))::width();
  localparam int EXTERN_BITS = outer_bits #(9)::width();
  localparam int NESTED_BITS = $bits(v_nested);
  localparam int ALIAS_BITS = $bits(v_bits);
  localparam int CHILD_BITS = $bits(bits_child.d);
  logic [CHILD_BITS-1:0] sized_from_child;
  localparam int D = sum(W) + 1;
  localparam int M1 = M2, M2 = M1;
  X x; s_t s[4]; link_t l; int q[$]; node h; box #(sub, W) bx; box bd; box #(sub, s) bo; box #(sub, A%[1]d) be; typedef box #(sub, 'x)::T bt; virtual ifc%[1]d #(.IW(W), .IT(e_t)) vi;
  logic [sum(3):0] w; logic [D-1:0] dw; logic [M1:0] mc;
  worse_t bad; oops_t oops; logic [C1:0] circ; logic [absent-1:0] z;
  logic [7:0] huge [W * 4194304]; localparam logic [7:0] LB [2048][1024] = '{default: 8'h1};
  cons #(cons #(cons #(nil))) cc; logic [$bits(cc.v):0] cv; down #(W+4)::A da; down #(5) dh;
  class own #(int n = 0); localparam int V = W * 10 + p%[1]d::thr #(n + 2)::U; p%[1]d::thr #(W) t; logic [V-1:0] v; endclass own #(1) ow; own #(2) ox; logic [$bits(ow.v)-1:0] ov; assign ov = own #(3)::V + thr #(3)::g(1) + $bits(ox.t.get());
  vw #(virtual ifc%[1]d #(.IW(W)), W) va; vw #(virtual ifc%[1]d #(.IW(3)), W) vb; vw #(virtual ifc%[1]d, 7) vc; logic [vw #(virtual ifc%[1]d #(.IW(3)))::L + vw #(virtual ifc%[1]d #(.IW(4)))::L:0] vl; assign vl = $bits(va.v.s) + $bits(vb.v.s);
  logic nq; ifc%[1]d #(.IW(W)) nb [nq] (); logic [3:0] nw; assign nw = nb.s; logic [1:0] nh; assign nh = nb.hs;
  assign w = sized(a) + $bits(e_t) + T[1].d;
  assign o = s[0];
  sel_t sv; assign sv = SL + sel(7);
  assign w = pick(s[1], 3, 0) + pick(s[2], 1, 1) + loop(2);
  initial begin
    q = q.find(it) with (it > W && it.index < 3);
    w = vi.s; vi.t = A%[1]d;
    h = new; h.self.next.v = h.f(); $display(l.n.self.next.n, x.e, top.u.w, huge[0], LB[1][2]);
    dw = up(s[0].d) + up(1, 2) + nowhere(3); upt(dw);
    dw = vup(1); dw = upt(2); dw = up(h); ui%[1]d.r(1); vup(dw);
    w(1); gq[1].v(1); vi.s(1); nb[0].s(1);
  end
  for (genvar gg = 0; gg < 2; gg++) begin : gq int v; end
  function automatic int calls(); upt(1); return 0; endfunction
endmodule
`, i)
	}
	// Tasks and functions the modules above call by a simple name (LRM 23.8.1).
	b.WriteString("module top;\n  logic [1:0] w;\n  function automatic logic [3:0] up(logic [7:0] a); return a; endfunction\n  task automatic upt(int v); endtask\n  function void vup(int a); endfunction\n")
	for i := range n {
		fmt.Fprintf(&b, "  m%d u%d (.a('0), .o());\n", i, i)
		fmt.Fprintf(&b, "  ifc%d #(.IW(5)) i%d ();\n  mi%d #(.G(3)) ui%d (.port(i%d));\n", i, i, i, i, i)
		fmt.Fprintf(&b, "  mx%d ux%d (.port(i%d.mx));\n", i, i, i)
		fmt.Fprintf(&b, "  rc%d ur%d (.port(i%d));\n", i, i, i)
	}
	// Enums written as types in headers, valued by each instance (LRM 6.19), and
	// one in a with clause, whose iterator has a type of its own there.
	b.WriteString("  hv hv1 (); hv #(5) hv2 (); he h1 (.p(), .q()); he #(.W(9)) h2 (.p(), .q()); he #(.W(1), .T(int)) h3 (.p(), .q()); hc #(3) hx; hc #(.W(5), .T(byte)) hy; int hz = hc #(.W(5), .T(byte))::CB;\n")
	// Type overrides: elaboration keys these instances by the fingerprint
	// of a package's struct, which the struct keeps.
	b.WriteString("  m0 u (.a('0), .o());\n  m0 #(.X(p0::s_t)) tx0 (.a('0), .o());\n  m1 #(.X(p0::s_t)) tx1 (.a('0), .o());\nendmodule\n")
	b.WriteString("module he #(int W = 4, enum logic [W:0] {VA = 1, VB} vp = VB, type T = enum logic [W:0] {HA = W, HB}, int n = $bits(enum {HC = HB + 1, HD})) (input enum {PA = 2 * W, PB} p, input struct packed {enum logic {SA, SB} e; logic [SB:0] f;} q); localparam int x = HB + HD + PB; typedef enum logic [3:0] {QA = W, QB = 1} qt [2]; qt qv; assign qv[0] = QB; int nw[$]; let hl(byte a) = $bits(enum {LX = $bits(a)}); initial nw = nw.find with (item > nw.sum(k) with (k + item.index + $bits(enum {NW = $bits(item.index)}))); logic [x:0] v; T t; int k[$], r[$]; for (genvar i = 0; i < $bits(enum {GA = $bits(i), GB}); i += 16) begin : g logic [GB+i:0] w; assign w = PA; end function automatic enum {RA = W, RB} f(enum {FA = W, FB} a = FB); for (enum {LA, LB} s = LA; s != LB; s = LB) return RB; return RA; endfunction assign v = f() + HB; initial r = k.find(z) with (z > $bits(enum {WA = $bits(z)}) + WA); endmodule\nclass hc #(int W = 1, enum logic [W:0] {VA = 1, VB} vp = VB, type T = enum {CA = W, CB}, int n = CB); typedef enum logic [2:0] {QA = W, QB = 1} qt; rand T x; logic [CB:0] y; constraint l { x < $bits(enum {KA = $bits(x)}) + KA; } endclass\n")
	// Values made of earlier members, of functions of them, and of the values a
	// class gives an enum written outside it.
	b.WriteString("module hv #(int W = 2); typedef enum logic [15:0] {A0 = W, A1 = A0 * 3, A2 = A1 + A0, A3 = hf(A2), A4 = A3 - A1, A5, A6 = A5 * 2, A7 = A6 | A0, A8, A9, A10, A11 = A10 + 9, A12, A13, A14, A15, A16 = A15 + A1, A17} t; function automatic int hf(int i); t v = A1; return v + i + 40; endfunction t v; assign v = A17; localparam t P = A16; logic [P:0] w; assign w = A11 + hx::K; let hs(int a) = $bits(enum {a = A2, HB = a * 3}); hw #(W) c; hw #(.N(W + 1)) d; endmodule\nclass hw #(int N = 1); int q[$]; rand int x; extern function int f(int i); extern constraint k; typedef enum {XA = N * 5, XB = XA * 3} t; endclass function int hw::f(int i); enum {FA = N, FB = FA * 7} v; v = FB; q = q.find with (item > $bits(enum {item = N, HI = item * 2})); return v + XB; endfunction constraint hw::k { x > $bits(enum {KA = N, KB = KA + 5}) + KB; }\npackage hx; typedef enum {A = 7, B = A * 3, C} t; localparam t K = C; endpackage\n")
	// Modules nested in others read the values of the instance around them (LRM
	// 23.4), which the lanes and workers reach through forks of its environment.
	b.WriteString("interface nb #(int W = 1); logic [W-1:0] d; typedef logic [W-1:0] t; endinterface\nmodule no #(int N = 1, type T = logic, parameter U = 1) (nb p, input logic [N-1:0] a, output logic [N-1:0] y); localparam int L = N * 2; typedef logic [N-1:0] vec; typedef enum {A = N, B} en; function automatic int f(vec x); return x + N; endfunction class C #(int Q = N); logic [N-1:0] m; T t; endclass logic [N-1:0] s; module ni #(int P = N, Q = L) (input vec i, output logic [N-1:0] o); T t; vec v; C #(P) c; en e; typedef p.t pt; pt x; enum bit [2:0] {G = N, H} g; assign x = p.d; assign o = i & s; assign v = f(i) + $bits(U); module nd; logic [L-1:0] w; localparam int K = $bits(T) + $bits(w) + P + B; if (K == 9) $error(\"nd\"); initial w = p.d; endmodule nd d (); nb #(N) q (); if (N > 2) no #(N - 1, T) r (q, i[N-2:0], v[N-2:0]); endmodule ni u (a, y); ni #(3) w (a, s); endmodule\nmodule nt; logic [1:0] a, b; logic [2:0] c, d; nb #(2) x (); nb #(3) z (); no #(2, byte) u (x, a, b); no #(3, int, 4'd1) v (z, c, d); no #(2, byte) t (z, a, ); no w (x, a[0], ); endmodule\n")
	// Nested modules with an implicit instance, whose names others use, and ones
	// that have none and are judged for any values (LRM 23.4).
	b.WriteString("module nm #(int N = 1); int s, a [4]; module ni #(int P = N + 1); int q [P]; typedef struct {logic [P-1:0] m; int s;} t; t v; class C #(int Q = P); int z [Q]; endclass C #(P) c; module nj; string s; int b [P]; initial begin b = ni.q; s = \"x\"; c.z = b; end endmodule initial q = nk.r; endmodule defparam ni.P = 4; module nk #(int P = 4); int r [P]; assign s = $bits(ni.v); endmodule program np; initial a = ni.q; endprogram module nn #(int P = 1) (input logic [P-1:0] x); string s; int q [P], b [3]; class D #(int Q = P); int z [Q-1]; endclass D #(1) d; logic [7:0] v; initial begin s = a[0]; q = b; q = ni.q; ni.nosuch = 1; nowhere.y = 1; v[0 +: P-1] = v[0:P]; end module no; int s; assign s = x + N; endmodule nn #(P) u (x); endmodule initial a = ni.q; endmodule\nmodule nt2; nm x (); nm #(2) y (); defparam y.ni.P = 5; endmodule\n")
	// Drivers of a nested module that only elaboration finds an instance of, which
	// each elaboration gathers for itself (LRM 6.5, 23.4, 27.5).
	b.WriteString("module ng #(int N = 1); int v, e [4]; module ni #(int P = N); assign v = P; assign e[P] = 1; always_comb e[N+1] = nf(P); endmodule function int nf(int x); return x + N; endfunction if (N > 1) begin : g ni u (); end for (genvar i = 0; i < N; i++) begin : l int w; ni #(i) u (); assign w = v; end assign v = 2; assign e[2] = 3; endmodule\nmodule nh; ng a (); ng #(2) b (); ng #(3) c (); endmodule\n")
	// Drivers that the values of each instance, or its generate blocks, make
	// conflict (LRM 6.5, 23.10, 27.4), of which the model reads the text of a
	// module once for all who ask.
	b.WriteString("package pd; int k; typedef struct packed { logic r, s; } st; function int fk(int a); fk = a; endfunction function automatic st fs(int a); static int n; n = fk(a); fs.r = n[0]; endfunction endpackage interface di #(int W = 1); localparam int V = W + 1; function automatic void f(int x); endfunction endinterface module dd (output logic o); assign o = 1; endmodule module dr import pd::*; #(int N = 0, type T = logic) (di p); logic [7:0] a, b, d, e; logic [3:0] f [N+1]; uwire [3:0] u; logic c; function automatic int g(int x); return x + N; endfunction function void h(); d[N] = 1; endfunction assign a[1] = 1; assign a[g(1)] = 1; assign a[$bits(T)-:2] = 1; assign a[p.V] = 1; for (genvar i = 0; i < N; i++) begin : l always_ff @(posedge c) b[i+1] <= 1; dd x (b[2]); end if (N > 1) assign u = 1; assign u[N%4] = 1; always_comb begin h(); c = pd::fk(N) > 0 && fs(N).r; if (N) e[0] = 1; for (int i = 0; i < N; i++) e[i] = 1; foreach (f[i]) f[i] = 1; end always_comb case (N) 2: e[1] = 1; default: ; endcase assign f[0] = 1, d[1] = 1, k = N; assign e[7] = 1, e[7] = 0; int m, n; logic [3:0] q; function int fp(int x); fp = x; endfunction function void fq(int x); x++; if (x > N) n = fp(x); endfunction always_comb m = fp(1); assign a[6] = fp(2); initial if (N && c) begin fq(1); for (byte i = 254; i < N; i++) q[i+2] = fp(i); while (N == 2) q = 0; end assign q[1] = 1; always_comb n = $size(fp(1)); always @(posedge c) begin assert property (fp(1) == 1); for (int i = 0; i < 3; i++) for (int j = 0; j < 3; j++) if (i > j + N) q[fp(j)] = 1; for (int i = 0; i < 4; i++) for (int j = i; j < N; j++) begin if (i == N) break; r.f(j); p.f(i); vd.f(i); pd::fk(j); q[i] = j; end end dl r (); virtual di vd; assign q[3] = 1; typedef enum {MA, MB, MC} me; me mx; localparam me MX = MB; int mq [$]; T mt; class mc; static int s; localparam int P = 1; endclass mc mo; let ml(x) = x + N; logic [3:0][3:0] w; assign w[2][1] = 1; always @(posedge c) begin for (int i = 0; i < mx.num(); i++) for (int j = 0; j <= i; j++) w[j][N%4] = 1; if (mc::s > N) w[MX.next()] = 1; w[$size(mt)] = 0; for (int i = 0; i < mq.size() + mo.P; i++) w[ml(i)][vd.V] = 1; end endmodule module dl; function automatic void f(int x); endfunction endmodule module dt; di i (); di #(3) j (); dr s (i); dr #(1) t (i); dr #(2, byte) v (j); dr #(2) w (i); endmodule\n")
	// Writes to whole elements and instances, some by the name of an instance
	// elsewhere, which asks for the names of them all once.
	b.WriteString("module dw #(int N = 1) (input logic c); int v, n; initial begin begin : b forever @(posedge c) n++; end v = N; end always @(negedge c) disable dw.b; assign v = 2; endmodule module dy (input logic c); dw a (c); dw #(2) b (c); endmodule\n")
	b.WriteString("module ny; initial begin nz.nx = 1; ob.v = 2; end endmodule\nmodule nz; module nx; int v; endmodule module nw; endmodule nw ob (); ny u (); initial begin nx.v = 1; nz.ob = 1; nz.nx = 2; end bind nw ny q (); endmodule\n")
	// Sizes judged where they are written, without values for the parameters, and
	// in each instance and specialization (LRM 10.9, 7.3.1, 23.10).
	b.WriteString("module sz #(int N = 2, type T = logic [N-1:0]) (); int e [N] = '{1, 2, 3}; union packed {T a; logic [2:0] b; logic [3:0] c;} v; T k [N-1] = '{default: 1}; class c #(int M = N); int z [M] = '{1, 2}; endclass c #(3) h; function automatic void f(ref T x); endfunction logic [2:0] w; initial begin f(w); e = {1, 2}; w = {>>{e}}; end module n; int g [N] = '{1, 2}; endmodule n u (); endmodule module szt; sz a (); sz #(3) b (); sz #(4, byte) d (); endmodule\n")
	// The same in bodies written outside their class (LRM 8.24), ref arguments of
	// what a specialization or instance holds (LRM 13.5.2), and streams (LRM
	// 11.4.14.3).
	b.WriteString("class oc #(int N = 2); int a [N]; extern function void g(); extern task t(ref logic [N-1:0] x); constraint k; static function automatic void s(ref logic [N:0] x); endfunction endclass function void oc::g(); int e [N] = '{1, 2}; logic [2:0] v; a = {1, 2}; s(v); {>>{a}} = v; endfunction task automatic oc::t(ref logic [N-1:0] x); int e [N-2]; endtask constraint oc::k { a[0] == N; }\ninterface oi #(int N = 2); function automatic void f(ref logic [N-1:0] x); endfunction endinterface module oq (oi p); logic [2:0] v; initial p.f(v); endmodule module os #(int N = 2) (); typedef int nt [N-2]; nt nv; function automatic void og(ref logic [N-1:0] x); endfunction class od #(int M = 1); function void f(); logic [2:0] q; og(q); j.f(q); os.og(q); endfunction endclass od #(3) oy; logic [2:0] v; int l [N]; oc #(N) h; oi #(N) i [2] (); oi #(N) j (); oq q (j); initial begin h.t(v); oc #(N)::s(v); i[1].f(v); j.f(v); {>>{l}} = v; if (N == 3) {<<{l}} = v; end assign {>>{v}} = l; endmodule module ot; os a (); os #(3) b (); os #(4) c (); endmodule\n")
	// Streams under a constant case (LRM 12.5.2), and as wide as what a modport
	// expression, a clocking block or a function of another instance makes them
	// (LRM 25.5.4, 14.3, 13.4.1).
	b.WriteString("interface wj #(int P = 2); logic [P-1:0] nq; endinterface interface wi #(int N = 2, type T = logic) (input c); logic [N-1:0] q; T t; wj #(N) jj (); function automatic logic [N-1:0] f(logic [N-1:0] x); return x; endfunction clocking cb @(posedge c); input q; input h = t; input k = {q, jj.nq}; endclocking modport m(input .z(q), .zt(t), .zc({q, t}), clocking cb); endinterface module ws #(int N = 2) (wi.m p, interface g); logic [2:0] v; logic [N-1:0] a; int l [N]; initial begin case (N) inside 2: {>>{v}} = p.z; [3:$]: {>>{v}} = p.cb.h; default: v = ({>>{p.zc}}); endcase case (N) 3: {>>{l}} = a; 4: begin static logic [2:0] x = {>>{a}}; end endcase {>>{v}} = g.cb.k; end endmodule module wt; logic c; wi #(2) i (c); wi #(4, byte) j [2] (c); virtual wi #(3, int).m h; ws x (i, i); ws #(3) y (j[1], j[0]); ws #(4) z (i, j[1]); logic [6:0] w; initial begin {>>{w}} = h.zt; {>>{w}} = h.cb.h; {>>{w}} = i.f(w); w = {>>{wt.i.f(w)}}; end endmodule\n")
	// Constraints and loops over what a type parameter gives (LRM 18.5.4, 12.7.3).
	b.WriteString("class uq #(type T = int, int N = 2); rand T a [N]; rand real r; rand bit [N-1:0] v; constraint k { unique {a, r}; foreach (a[i]) unique {a[i], v}; } extern constraint o; function void f(); foreach (a[i, j]) begin end endfunction endclass constraint uq::o { unique {r, a[0]}; } module ur #(type T = byte) (); uq #(T) x; uq #(T, 3) y; uq z; wire [2:0] o, i; and g [$bits(T)] (o, i, i); endmodule module ut; ur a (); ur #(real) b (); ur #(logic [2:0]) c (); endmodule\n")
	// Objects of another instance, named where its parameters have other values or
	// none (LRM 23.6, 25.9).
	b.WriteString("interface ow #(int N = 2); class K; logic [N-1:0] q; function automatic void r(ref logic [N-1:0] x); endfunction endclass class S extends K; K in = new; endclass K k = new; S o = new; endinterface class ou; virtual ow #(3) i; logic [2:0] v; function void f(); {>>{v}} = i.o.in.q; i.k.r(v); v = {>>{ov.a.k.q}}; endfunction endclass module or_ #(int N = 1) (ow p); logic [2:0] v; initial begin p.k.r(v); {>>{v}} = p.o.q; end endmodule module ov; ow #(3) a (); ow b (); or_ c (a); or_ #(2) d (b); ou h; logic [2:0] v; initial begin v = {>>{b.o.in.q}}; {>>{v}} = a.k.q; end endmodule\n")
	// Types that an instance declares, and sizes that name another instance (LRM
	// 6.22, 20.6.2).
	b.WriteString("interface tw #(int N = 2) (input clk); typedef enum logic [N:0] {A, B} e_t; typedef struct {int a; e_t m; e_t n [2];} s_t; e_t e, ar [2]; s_t s; function e_t f(); return A; endfunction clocking cb @(posedge clk); inout e, s; output x = ar; endclocking class K; e_t m; logic [$bits(e)-1:0] q; endclass K k = new; initial begin cb.e <= A; tw.e = cb.e; s = cb.s; end endinterface module tv #(int N = 1) (input clk); tw #(N) a (clk), b [2] (clk); class H; logic [$bits(a.e)-1:0] q; endclass H h = new; initial begin a.e = a.f(); a.s = '{1, a.e, '{a.A, a.k.m}}; b[0].e = b[1].e; b[0].cb.e <= b[0].ar[1]; a.ar = a.cb.x; end endmodule module tx; logic clk; tv u (clk); tv #(3) w (clk); logic [3:0] v; initial begin u.a.e = u.a.cb.e; u.a.e = w.a.e; {>>{v}} = w.h.q; w.a.s = u.a.s; end endmodule\n")
	// Once is enough for what takes the whole of a limit, 8 times over with
	// -race: every goroutine still meets it, and what the model remembers of it.
	b.WriteString("typedef class vc; interface vb #(int W = 9); vc #(W) h; logic [$bits(h.m):0] q; vc #(W, 0) g; logic [$bits(g.m):0] r; modport mp (input .p(q), .o(r)); endinterface  class vc #(int W = 1, int K = 7); virtual vb #(W+1).mp v; logic [((W >= K) ? 1 : K == 0 ? $bits(v.r) : $bits(v.p)):0] m; endclass\npackage loops;  typedef class lp; class lq; typedef lp #(1)::A B; localparam int V = lp #(1)::V; static lp #(2) h; endclass  class lp #(int i = 0, int j = $bits(lp #(i, 2)::D), type U = lp #(i+1)::A); typedef lp #(i+1)::A A; typedef struct { lp #(2*i)::S x; lp #(2*i+1)::S y; } S; typedef logic [j:0] D; typedef lq::B E [$bits(lq::h.v)]; localparam int V = lq::V; D v; endclass  class base #(type T = int); typedef T A; endclass class lb #(int i = 0) extends base #(lb #(i+1)::A); localparam int V = lb #(i+1)::V; endclass  typedef lp #(3)::D ld_t; typedef lp #(4)::S ls_t; endpackage\n")
	b.WriteString("package longs; localparam string S = {32768{\"abcdefgh\"}}, T = {S, \"x\"}; localparam string A [2] = '{S, T}; localparam int L = T.len(), Z = S == T; class ls #(string s = S); localparam string U = {s, T}; logic [U.len()-1:0] v; endclass endpackage\nmodule lg import longs::*; #(parameter string D = {S, T}); localparam string E = {D, A[1]}; logic [E.len()-1:0] e; ls #(E) h; endmodule\nmodule endless import loops::*; #(parameter int W = 8); vc #(3) vh; logic [$bits(vh.m)-1:0] vm; logic [$bits(top.w):0] tw; lb #(W)::A ba; lp #(W)::A la; lp #(W)::E le; ld_t ld; ls_t ls; logic [lp #(5)::V:0] lv; assign ld = $bits(lp #(W)::D); class up #(int i = 0); static function int f(); if (i < 8) return 1; return $bits(up #(i+1)::A) + 1; endfunction localparam int F = f(); typedef logic [F-1:0] A; A v; endclass up #(8)::A a; if ($bits(a) == 3) $error(\"a\"); up #(9) h; assign a = h.v; lg l1 (); lg #({longs::T, \"y\"}) l2 (); endmodule\n")
	return b.String()
}

// analyse is what a language server's diagnostics pass does with a model.
func analyse(c *sema.Compilation, m *sema.Model) []string {
	var out []string
	add := func(ds []diag.Diagnostic) {
		for _, d := range ds {
			out = append(out, fmt.Sprint(d))
		}
	}
	add(m.CheckStatementsIn(nil))
	add(m.CheckNamesIn(nil))
	design, ds := elab.Elaborate(context.Background(), c, elab.Options{CheckAssignments: true})
	add(ds)
	add(lint.Run(context.Background(), lint.Input{Comp: c, Design: design}, lint.Config{}))
	slices.Sort(out)
	return out
}

// query is what a language server's hover and navigation ask of a model.
func query(m *sema.Model, f *ast.File) {
	us, _ := m.UnitScope(f.Path)
	var visit func(s *sema.Scope)
	visit = func(s *sema.Scope) {
		for _, sym := range s.Symbols() {
			m.TypeOf(sym)
			if sym.Kind == sema.SymParameter {
				m.ParamValue(sym, nil)
			}
			if sym.Child != nil && sym.Child != s {
				visit(sym.Child)
			}
		}
	}
	visit(us)
	for _, d := range f.Decls {
		s, ok := m.ScopeOf(d)
		if !ok {
			continue
		}
		visit(s)
		ast.Walk(inspect(func(n ast.Node) {
			switch e := n.(type) {
			case *ast.MemberSelect:
				m.MemberSymbol(s, e)
			case ast.Expr:
				m.Query(s, e)
			}
		}), d)
	}
}

type inspect func(ast.Node)

func (f inspect) Visit(n ast.Node) ast.Visitor {
	if n != nil {
		f(n)
	}
	return f
}

// A model shared by a diagnostics pass and queries must give what each would
// alone; run with -race.
func TestSharedModel(t *testing.T) {
	toks, _ := preprocessor.Preprocess("c.sv", concurrentSource(12), nil)
	f, errs := parser.Parse("c.sv", toks)
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	compile := func() (*sema.Compilation, *sema.Model) {
		c := sema.NewCompilation(sema.Options{})
		c.AddFile(f)
		return c, c.Model()
	}
	c, m := compile()
	alone := analyse(c, m)
	for range 5 {
		c, m := compile()
		var wg sync.WaitGroup
		var got [2][]string
		for i := range got {
			wg.Add(1)
			go func() { defer wg.Done(); got[i] = analyse(c, m) }()
		}
		for range 4 {
			wg.Add(1)
			go func() { defer wg.Done(); query(m, f) }()
		}
		wg.Wait()
		for _, g := range got {
			if !slices.Equal(g, alone) {
				t.Errorf("shared: %d diagnostics, alone: %d\nonly shared: %q\nonly alone: %q", len(g), len(alone), minus(g, alone), minus(alone, g))
				return
			}
		}
	}
}

func minus(a, b []string) (out []string) {
	for _, x := range a {
		if !slices.Contains(b, x) {
			out = append(out, x)
		}
	}
	return out
}

// A diagnostic raised while filling the shared cache reaches only the caller
// that filled it, so no check may depend on being that caller: a pass must
// report the same after queries as before them.
func TestQueriesBeforeAPassHideNothing(t *testing.T) {
	for _, src := range append([]string{
		`module m; nope_t v; initial v = 0; endmodule`,
		`module m; typedef nope_t t; t v; endmodule`,
		`module m; logic [nope:0] v; endmodule`,
		`module m; typedef logic [nope:0] t; t v; endmodule`,
		`module m; typedef struct { logic [nope:0] a; nope_t b; } s; s v; endmodule`,
		`module m; typedef enum logic [1:0] { A = 9, B = nope } e; e v; endmodule`,
		`module m; localparam int P = nope; logic [P:0] v; endmodule`,
		`module m; localparam int A = B; localparam int B = A; logic [A:0] v; endmodule`,
		`module m; typedef a b; typedef b a; a v; endmodule`,
		`package p; class c; nope_t x; function nope_t f(nope_t a); endfunction endclass endpackage module m import p::*; c h; initial h = new; endmodule`,
		`module m; function logic [nope:0] f(); return 0; endfunction int x; initial x = f(); endmodule`,
		`module m; function void f(nope_t a); endfunction initial f(1); endmodule`,
		`package p; localparam int N = nope; endpackage module m import p::*; logic [N:0] v; endmodule`,
		`module m(input nope_t a, input logic [nope:0] b); endmodule`,
		`module m; function int f(int k); return k / 0 + nope; endfunction localparam int P = f(1); logic [P:0] v; endmodule`,
		`module m #(parameter type T = nope_t); T v; endmodule`,
		`class C #(int P = 1); endclass module m; function automatic C #(1,2) f(); return null; endfunction initial $display(f()); endmodule`,
		`class C #(int P = 1); endclass module m; function automatic int f(C #(1,2) h); return 0; endfunction int x; initial x = f(null); endmodule`,
	}, slices.Concat(claimShapes, loopShapes())...) {
		toks, _ := preprocessor.Preprocess("c.sv", src, nil)
		f, _ := parser.Parse("c.sv", toks)
		pass := func(queryFirst bool) []string {
			c := sema.NewCompilation(sema.Options{})
			c.AddFile(f)
			m := c.Model()
			if queryFirst {
				query(m, f)
			}
			return analyse(c, m)
		}
		if alone, after := pass(false), pass(true); !slices.Equal(alone, after) {
			t.Errorf("%s\nlost %q, added %q", src, minus(alone, after), minus(after, alone))
		}
	}
}

// claimShapes call a function with a ref formal of a named type from inside
// each kind of declaration whose type or value the model works out under its
// claim (LRM 13.5.2 checks the actual against the formal's type): a typedef,
// a struct member, a class property, an enum base, a variable, a type
// parameter, a parameter value, a subroutine's return and argument types, and
// a constant function's body, in a package, a module and $unit; and a ref
// formal whose own type calls the function.
var claimShapes = func() []string {
	const pkg = `package p; typedef logic [7:0] byte_t; function automatic int f(ref byte_t x); return 1; endfunction logic [7:0] v; `
	return []string{
		pkg + `typedef logic [f(v):0] t; endpackage module m; p::t w; endmodule`,
		pkg + `typedef struct packed { logic [f(v):0] a; } s_t; endpackage module m; p::s_t w; endmodule`,
		pkg + `class c; logic [f(v):0] a; endclass endpackage module m; p::c h; initial begin h = new; $display(h.a); end endmodule`,
		pkg + `typedef enum logic [f(v):0] { A } e_t; endpackage module m; p::e_t w; endmodule`,
		pkg + `logic [f(v):0] w; endpackage module m; initial $display(p::w); endmodule`,
		pkg + `localparam type T = logic [f(v):0]; endpackage module m; p::T w; endmodule`,
		pkg + `localparam int P = f(v); endpackage module m; logic [p::P:0] w; endmodule`,
		pkg + `function automatic logic [f(v):0] g(logic [f(v):0] a); return a; endfunction endpackage module m; int w; initial w = p::g(1); endmodule`,
		pkg + `function automatic int g(); byte_t y; return f(y); endfunction localparam int Q = g(); endpackage module m; logic [p::Q:0] w; endmodule`,
		`module m; typedef logic [7:0] byte_t; function automatic int f(ref byte_t x); return 1; endfunction logic [7:0] v; typedef logic [f(v):0] t; t w; endmodule`,
		`typedef logic [7:0] byte_t; function automatic int f(ref byte_t x); return 1; endfunction logic [7:0] v; typedef logic [f(v):0] t; module m; t w; endmodule`,
		// A ref formal whose type's size calls the function itself.
		`module m; logic [7:0] v; function automatic int f(ref logic [f(v):0] x); return 1; endfunction initial $display(f(v)); endmodule`,
	}
}()

// queryFromEnd asks about each declaration of f, last first, and in each the
// type of every symbol, last first, then every expression.
func queryFromEnd(m *sema.Model, f *ast.File) {
	for _, d := range slices.Backward(f.Decls) {
		s, ok := m.ScopeOf(d)
		if !ok {
			continue
		}
		for _, sym := range slices.Backward(s.Symbols()) {
			m.TypeOf(sym)
		}
		ast.Walk(inspect(func(n ast.Node) {
			if e, ok := n.(ast.Expr); ok {
				m.Query(s, e)
			}
		}), d)
	}
}

// The model's claim is not reentrant, so code holding it that asks the Model
// again waits for itself forever (a ref argument's formal type was resolved
// that way). Each shape is checked alone, after queries and shared, and fails
// within a deadline instead of hanging the test binary.
func TestClaimHoldingShapesFinish(t *testing.T) {
	for _, src := range claimShapes {
		toks, _ := preprocessor.Preprocess("c.sv", src, nil)
		f, _ := parser.Parse("c.sv", toks)
		compile := func() (*sema.Compilation, *sema.Model) {
			c := sema.NewCompilation(sema.Options{})
			c.AddFile(f)
			return c, c.Model()
		}
		done := make(chan struct{})
		go func() {
			defer close(done)
			// Asked from the end, the module's use is the first thing the
			// model works out, so the call is bound under the claim that
			// resolves the declaration holding it, before the formal's type
			// is published.
			_, m := compile()
			queryFromEnd(m, f)
			analyse(compile())
			c, m := compile()
			query(m, f)
			analyse(c, m)
			c, m = compile()
			var wg sync.WaitGroup
			wg.Go(func() { analyse(c, m) })
			wg.Go(func() { query(m, f) })
			wg.Wait()
		}()
		select {
		case <-done:
		case <-time.After(30 * time.Second):
			var stacks strings.Builder
			pprof.Lookup("goroutine").WriteTo(&stacks, 2)
			t.Fatalf("did not finish, a claim is probably taken twice:\n%s\n%s", src, stacks.String())
		}
	}
}
