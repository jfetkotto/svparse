// lrm: 23.5
// expect: pass
// The header of an extern module may import a package (module_nonansi_header
// and module_ansi_header in Annex A.1.2), and its parameters and ports are
// written against it (26.3); a module written with (.*) takes them all.
package p;
  typedef logic [3:0] t;
  localparam int K = 7;
endpackage

extern module m import p::*; #(parameter int W = K) (input t a);
module m (.*);
  localparam int L = W;
endmodule

module top;
  logic [3:0] x;
  m u(.a(x));
endmodule
