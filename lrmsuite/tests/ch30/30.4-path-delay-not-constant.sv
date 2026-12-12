// lrm: 30.5
// expect: error
// kind: semantic
// error-line: 7
module m (input a, output y);
  int d;
  specify (a => y) = d; endspecify
endmodule
