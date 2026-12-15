// lrm: 6.5 10.3 10.4
// expect: error
// kind: semantic
// error-line: 8
// A net can only be driven by a continuous assignment, a port or a primitive.
module m;
  wire w;
  initial w = 1'b1;
endmodule
