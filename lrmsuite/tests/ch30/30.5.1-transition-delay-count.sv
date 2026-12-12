// lrm: 30.5.1
// expect: error
// kind: semantic
// error-line: 6
module m (input a, output y);
  specify (a => y) = (1, 2, 3, 4, 5); endspecify
endmodule
