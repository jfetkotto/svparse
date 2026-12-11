// lrm: 11.2.1
// expect: error
// kind: semantic
module m;
  int v;
  localparam int A = v + 1;
endmodule
