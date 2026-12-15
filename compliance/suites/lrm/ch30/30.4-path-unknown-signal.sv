// lrm: 30.4.1
// expect: error
// kind: semantic
// error-line: 6
module m (input a, output y);
  specify (nosuch => y) = 1; endspecify
endmodule
