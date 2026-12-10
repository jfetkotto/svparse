module leaf (input logic [3:0][1:0] i, output logic [7:0] o);
  assign o = i;                        // want
endmodule

module top (input logic [3:1][1:0] a, input logic [7:0] v, output logic [5:0][1:0] b, output logic [1:0][3:0] c, output logic [7:0] w);
  assign b = a;                        // want
  assign c = v;                        // want
  logic [1:0][3:0] d = v;              // want
  leaf u (.i(v), .o(w));               // want
endmodule

module par;
  localparam logic [1:0][3:0] P = 8'hA5;  // want
  localparam Q = 8'hA5;                   // untyped: takes the value's type
endmodule

module cond (input logic c, input logic [3:0][1:0] q, output logic [3:0][1:0] p);
  assign p = c ? q : '0;               // want: the conditional is a plain vector
endmodule
