// lrm: 6.5 10.3.2
// expect: error
// kind: semantic
// error-line: 8
module m;
  logic a, v;
  assign v = a;
  initial v = 1'b0;
endmodule
