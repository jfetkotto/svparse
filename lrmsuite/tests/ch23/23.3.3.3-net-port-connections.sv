// lrm: 23.3.3.3 23.3.3
// expect: pass
// A port of a built-in net type connects to a net or, as an input, to any
// expression.
module sub (input wire a, output wire y, inout wire z);
  assign y = a;
endmodule
module top;
  logic v;
  wire o, io;
  sub u (.a(v & 1'b1), .y(o), .z(io));
endmodule
