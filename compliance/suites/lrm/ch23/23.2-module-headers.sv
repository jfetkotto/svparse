// lrm: 23.2 23.2.1
// expect: pass
package pkg; typedef logic t_t; endpackage
module m1; endmodule
module m2 (); endmodule
module m3 #() (); endmodule
module m4 #(parameter int P = 1, localparam int Q = 2) (input logic a, output logic b); endmodule
module automatic m5; endmodule
module static m6; endmodule : m6
macromodule m7; endmodule
module m8 (a, b); input a; output b; endmodule
module m9 (.p(a), .q(b[0])); input a; input [1:0] b; endmodule
module m10 (input a, b, output c); endmodule
module m11 (input logic [3:0] a, b = 4'h1, output wire [3:0] c); endmodule
module m12 import pkg::*; (input t_t a); endmodule
