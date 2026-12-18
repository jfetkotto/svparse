// lrm: 30.4.1
// expect: error
// kind: semantic
// error-line: 6
module m (input a, output y, z);
  specify (y => z) = 1; endspecify
endmodule
