//= module non-ANSI header
module m (a, b); input a; output b; endmodule
//= null ports in a non-ANSI header
module m (a, , .b(), ); input a; endmodule
//= null ports alone
module m (,); endmodule
//= module with an empty port list
module m (); endmodule
//= module ANSI header with parameters and imports
module automatic m import p::*; #(parameter int W = 8, localparam L = W*2, type T = logic) (input logic [W-1:0] a, output T b); endmodule : m
//= macromodule
macromodule m; endmodule
//= module with timeunits
module m; timeunit 1ns / 1ps; timeprecision 1ps; endmodule
//= interface with modports
interface automatic i #(parameter W = 1) (input clk); logic [W-1:0] d; modport s (input d, output clk), t (import f, export task g(), clocking cb, output .p(d[0])); endinterface
//= program
program p (input a); initial $display(a); endprogram
//= package with export
package p; import q::a, q::b; export q::a; export *::*; endpackage
//= virtual class extending and implementing
virtual class automatic c #(type T = int) extends b #(T) (1, 2) implements i1, i2 #(8); endclass
//= interface class
interface class ic extends a, b; pure virtual function void f(); typedef int t; localparam P = 1; endclass
//= pure virtual methods with class item qualifiers after
virtual class c; pure virtual protected function int f(int a); pure virtual static local task t(); int after; endclass
//= config
config cfg; localparam S = 1; design lib.top other; default liblist a b; cell lib.c use d.e : config; instance top.u liblist f; endconfig
//= bind
module m; bind target_mod : i1, i2 chk #(.W(8)) c1 (.*); bind top.u chk c2 (a); endmodule
//= bind to a name that starts at the root
bind $root.top.u[1].v chk c (.*);
bind m : top.a, $root.top.b chk c ();
bind top . u [ 1 ] . v chk c ();
//= the parameter and port lists of an extern declaration
extern module en (a, , b);
extern module ep #() ();
extern module em (,);
//= elaboration tasks
module m; $fatal(1, "x"); $error("y"); $warning; $info(); endmodule
//= attribute instances on ANSI ports
module m(input a, (* anyconst *) output reg [3:0] f, (* keep, x = 1 *) input b); endmodule

// LRM 23.5: a "(.*)" header takes its ports from the extern declaration, and
// the body may declare them in the non-ANSI style.
extern module wc_m (input a, output b);
module wc_m (.*); input a; output b; endmodule

// An empty parameter port list makes body parameters local (LRM 6.20.1).
module empty_params #() (input wire a);
  parameter P = 1;
endmodule
//= a package with a lifetime
package automatic pa; function int f(int a); return a; endfunction endpackage package static ps; endpackage package pn; endpackage
