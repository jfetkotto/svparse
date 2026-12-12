// lrm: 23.3.3
// expect: error
// kind: semantic
// error-line: 8
module sub (output wire b); endmodule
module top;
  logic x, y;
  sub u (.b(x & y));
endmodule
