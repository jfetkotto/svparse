// lrm: 23.6
// expect: error
// kind: semantic
module sub; endmodule
module top;
  sub u ();
  logic r;
  initial r = u.nosuch;
endmodule
