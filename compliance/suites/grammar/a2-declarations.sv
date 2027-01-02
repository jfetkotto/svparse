//= parameters
module m; parameter signed [7:0] A = 1, B = 2; localparam type T = int, U = bit; parameter string S = "s"; localparam int Q[2] = '{1,2}; specparam sp = 1:2:3; endmodule
//= ports with defaults and unpacked dimensions
module m (input var int a [2] = '{0,0}, output reg [1:0] q = 0, inout wire logic w, ref logic r, interface.mp i, bus b [4]); endmodule
//= data declarations
module m; const var automatic int a = 1; var b; var [3:0] c; static bit d; int e [$], f [*], g [string], h [3:0][2], i [$:7]; endmodule
//= net declarations
module m; wire (strong0, weak1) #(1,2,3) w = a; trireg (large) t; wire logic signed [3:0] l; interconnect ic; uwire u [2]; supply0 gnd; endmodule
//= nettype
module m; nettype real r_t with pkg::res; nettype r_t alias_t; endmodule
//= typedefs
module m; typedef int a_t [4]; typedef enum bit [1:0] {A = 0, B[2], C[3:4] = 5} e_t; typedef struct packed signed { logic [3:0] a, b; } s_t; typedef union tagged { void V; int I; } u_t; typedef class c; typedef struct s; typedef enum e; typedef intf.t it; endmodule
//= types
module m; byte a; shortint b; longint c; integer d; time e; shortreal f; realtime g; chandle h; string i; event j, k = null; pkg::t l; cls#(int)::inner n; virtual interface ifc.mp v; type(a + b) x; var type(a) y; endmodule
//= imports and dpi
module m; import p::*, q::x; import "DPI-C" pure function int f(input int a); import "DPI-C" context c_n = task t(inout byte b []); export "DPI-C" task et; endmodule
//= functions
module m; function automatic signed [7:0] f(input int a, b = 2, output c, const ref d[$]); return a; endfunction : f function void g; input x; int y; y = x; endfunction function int h(); endfunction endmodule
//= tasks
module m; task automatic t(input a, ref static int b); #1; endtask : t task u; output o; o = 1; endtask endmodule
//= class constraints and properties
class c; rand int a; randc bit [1:0] b; local static int s; protected const int k = 1; constraint x { a > 0; } static constraint y { b != 0; } extern constraint z; pure constraint w; function new(); endfunction extern protected virtual task t(); endclass
//= modport and clocking
interface i; clocking cb @(posedge clk); default input #1step output negedge; input a, b = top.sig; output #2 c; inout d; endclocking default clocking cb; global clocking g @(clk); endclocking endinterface
//= covergroup
module m; covergroup cg (int lim) @(posedge clk); option.per_instance = 1; cp: coverpoint a iff (en) { bins lo[] = {[0:3]}; bins hi[2] = {[4:lim]}; ignore_bins ig = {7}; illegal_bins il = default; wildcard bins w = {4'b1??0}; bins tr = (1 => 2 => 3), (4 [*2] => 5); } x: cross cp, b { bins s = binsof(cp.lo) && !binsof(b) intersect {1}; } endgroup endmodule
//= assertions
module m; property p(x, y = 1); @(posedge clk) disable iff (rst) x |-> ##[1:3] y; endproperty sequence s; a ##1 b[*2] ##1 c[->1]; endsequence a1: assert property (p(a, b)) pass(); else fail(); assume property (@(posedge clk) not a); cover sequence (s); restrict property (p(1)); default disable iff rst; let l(a) = a + 1; endmodule
//= local variable formal arguments (LRM 16.8.2): c, d, h, k, z and w inherit local; e, f and x do not
module m; sequence l(local inout logic a, local logic b = b_d, c, d = d_d, logic e, f, local logic [1:0] g, h [2], k); 1; endsequence property q(x, local input int y, z [2] = '{0, 0}, w); 1; endproperty endmodule
//= defparam and alias
module m; defparam u.P = 1, v.w.Q = 2; wire a, b, c; alias a = b = c; endmodule
//= genvar
module m; genvar i, j; endmodule
//= virtual interface types in a typedef, a formal, a result and a property
package p; typedef virtual ifc vt1; typedef virtual interface ifc.mp vt2; typedef virtual ifc #(.W(4)) vt3; class c; virtual ifc #(.W(4)) h; function new(virtual ifc v1, virtual ifc #(4) v2, virtual interface ifc.mp v3); endfunction task t(input virtual ifc #(8) v4 [2]); endtask function virtual ifc #(4) get(); return h; endfunction endclass endpackage
//= static virtual interface properties
class c; static virtual ifc #(4) a; protected static virtual interface ifc.mp b; endclass
//= transitions that are only a repetition
module m; covergroup cg @(posedge clk); cp: coverpoint a { bins r5 = (1 [*5]); bins r24 = (1 [*2:4]), (2 [->3]); bins eq = (3 [=2]); } endgroup endmodule
//= qualified typedefs in a class, and a chain of class scopes
class w #(type T = int); typedef T inner_t; local typedef bit [3:0] lt; protected typedef w #(T) pt; endclass module m; w #(byte)::inner_t a; w #(byte)::pt::inner_t b; endmodule
//= anonymous program and pulse control specparams
program; task t; endtask function int f(); return 1; endfunction class c; endclass endprogram
module m(input a, output b); specify specparam PATHPULSE$a$b = (3.0:3.1:3.2, 4.0:4.1:4.2); specparam PATHPULSE$ = (1.0); specparam tRise = (1.0:2.0:3.0); (a => b) = 1; endspecify endmodule
//= non-ANSI interface ports
module n(clk, c_data, d2); input clk; counter_if.counter_mp c_data; counter_if d2; endmodule
//= overrides after each class scope
class o #(type T = int); class i #(type U = int); endclass o #(T)::i #(bit [3:0]) a = new; endclass module m; o #(byte)::i #(bit [14:0]) b = new; endmodule
class ca #(int N = 1); class cb #(type U = int); typedef U inner_t; endclass endclass
module mchain; ca #(2)::cb #(byte)::inner_t c; ca #(2)::cb::inner_t d; ca #(2)::cb #()::inner_t e; endmodule
//= an empty list of overrides after a class scope
class ce #(int p = 1); typedef logic [p-1:0] t; class cf; typedef int u; endclass endclass
module mempty; ce #()::t a; ce::t b; ce #()::cf::u c; ce #()::t d = ce #()::p; endmodule
//= names on successive lines
module m;
  typedef
    logic
    my_t;
  my_t
    a;
  p::my_t
    b;
  my_t [1:0]
    c,
    d;
  wire
    my_t
    e;
  sub
    #(.W(2))
    u0
    (.i(a));
  assign e =
    a;
  localparam int N =
    W0;
  localparam type T1 =
    logic;
  localparam type T2 = logic
    signed
    [3:0];
  localparam type T3 = int
    unsigned,
    T4 = p
    ::my_t;
  localparam type T5 = virtual
    interface
    ifc;
  localparam type T6 = enum
    logic [1:0]
    {A, B};
endmodule
//= a strength and a vectored or scalared qualifier before the data type
module m; wire scalared logic [3:0] a; wire (strong0, pull1) vectored logic [1:0] b, c = 0; trireg (small) logic d; endmodule

//= a delay on a net of a user-defined net type
module m; nettype real rn; rn #3 a; rn #2 b, c; rn #(1:2:3) d; interconnect #3 e; endmodule
module m #(parameter int N = 1, type T = int, U = real) (); endmodule module n; parameter type A = int, B = bit; localparam type C = int, D = real; endmodule
//= a name after a value parameter in a port list continues its list_of_param_assignments
module m #(int A = 1, B = 2, parameter logic [7:0] C = 3, D = 4, parameter E = 5, localparam byte F = 6, G = 7) (); endmodule
//= a typed or type entry after localparam stays local until the parameter keyword
module m #(localparam int A = 1, int C = 3, type T = int, parameter int D = 4, E = 5, localparam F = 6) (); endmodule
//= a type default on the line after its "="
module m #(type P =
    int unsigned) ();
  localparam type T =
    logic [7:0];
  parameter type U = bit, V =
    int signed, W =
    byte;
endmodule
//= implicit and explicit net data types after a system function call
module m; localparam B=$bits(logic); wire a; wire logic s; int q; endmodule
//= net delays following an explicit data type
module m(input wire logic n); localparam B=$bits(n); wire logic #1 q;
wire logic #(1,2,3) r; endmodule
//= a drive strength separates the net type from reg (LRM 6.7.1)
module m; wire (strong1,strong0) reg n = 1; endmodule
//= each net has its own assignment under a shared drive strength
module m; wire (strong0, strong1) logic #1 a = 1, b = 0; endmodule
