// lrm: 23.6
// expect: error
// kind: semantic
// error-line: 9
module sub; endmodule
module top;
  sub u ();
  logic r;
  initial r = u.nosuch;
endmodule
