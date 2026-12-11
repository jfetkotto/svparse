// lrm: 23.6
// expect: error
// kind: semantic
module top;
  logic a;
  logic r;
  initial r = a.b;
endmodule
