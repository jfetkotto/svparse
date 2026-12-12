// lrm: 11.5.1
// expect: error
// kind: semantic
// error-line: 9
// The part select must run in the direction of the declaration.
module m;
  logic [15:0] v;
  logic [3:0] r;
  initial r = v[0:3];
endmodule
