// lrm: 23.6
// expect: error
// kind: semantic
// error-line: 8
module top;
  logic a;
  logic r;
  initial r = a.b;
endmodule
