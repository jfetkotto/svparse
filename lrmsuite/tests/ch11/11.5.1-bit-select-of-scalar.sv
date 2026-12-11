// lrm: 11.5.1
// expect: error
// kind: semantic
module m;
  logic a, r;
  initial r = a[0];
endmodule
