// lrm: 6.7.1
// expect: error
// kind: semantic
// error-line: 7
// A built-in net type does not carry a real.
module m;
  wire real w;
endmodule
