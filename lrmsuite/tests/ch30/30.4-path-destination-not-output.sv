// lrm: 30.4.1
// expect: error
// kind: semantic
// error-line: 6
module m (input a, b, output y);
  specify (a => b) = 1; endspecify
endmodule
