// lrm: 23.3.3 23.3.3.1 23.3.3.2 23.3.3.3
// expect: pass
module sub (input wire a, output logic b, inout wire c, input logic [3:0] v, output wire [3:0] w);
endmodule
module top;
  logic x, y;
  wire z;
  logic [3:0] vec;
  wire [3:0] wv;
  sub u (.a(x), .b(y), .c(z), .v(vec), .w(wv));
endmodule
