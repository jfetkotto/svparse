// lrm: 17.2
// expect: error
// kind: semantic
// error-line: 7
module sub; endmodule
checker c;
  sub u();
endchecker
module top; c u(); endmodule
