// lrm: 6.5 10.3.2
// expect: error
// kind: semantic
module m;
  logic a, v;
  assign v = a;
  initial v = 1'b0;
endmodule
