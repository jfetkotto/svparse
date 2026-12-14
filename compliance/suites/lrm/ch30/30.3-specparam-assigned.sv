// lrm: 30.3
// expect: error
// kind: semantic
// error-line: 7
module m;
  specparam D = 3;
  initial D = 4;
endmodule
