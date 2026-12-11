// lrm: 17.2
// expect: error
// kind: semantic
module sub; endmodule
checker c;
  sub u();
endchecker
module top; c u(); endmodule
