module leaf (input logic [3:0][1:0] i, output logic [3:0][1:0] o);
  assign o = i;
endmodule

module top (input logic [3:0][1:0] a, input logic [1:0] p, q, r, s, input logic [7:0] v, output logic [3:0][1:0] b, output logic [7:0] w);
  assign b = a;                        // same shape
  assign b = '0;                       // fills any shape
  assign b = 0;
  assign b = {p, q, r, s};             // elements of the target's shape
  assign w = v;                        // plain vectors
  logic [0:0][7:0] one = v;            // one element is its element
  leaf u (.i(a), .o(b));
endmodule

module cond (input logic c, input logic [3:0][1:0] a, b, output logic [3:0][1:0] o);
  assign o = c ? a : b;                // each branch has the target's shape
endmodule

module mixed (input logic c, input logic [1:0][15:0] a, input logic [31:0] v, output logic [31:0] o);
  assign o = c ? a : v;                // branches differ: a plain vector
endmodule
