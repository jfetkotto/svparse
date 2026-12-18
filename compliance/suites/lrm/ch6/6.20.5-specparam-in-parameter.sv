// lrm: 6.20.5
// expect: error
// kind: semantic
// error-line: 8
// A parameter value is not allowed to depend on a specparam.
module m;
  specparam S = 3;
  parameter P = S;
endmodule
