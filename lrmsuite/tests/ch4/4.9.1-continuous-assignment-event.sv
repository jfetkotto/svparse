// lrm: 4.9.1
// expect: pass
// A continuous assignment is a process sensitive to its operands.
module m (input logic a, b, output wire y);
  assign y = a & b;
endmodule
