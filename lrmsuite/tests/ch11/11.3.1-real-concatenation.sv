// lrm: 11.3.1
// expect: error
// kind: semantic
module m;
  real a;
  logic [63:0] v;
  initial v = {a, a};
endmodule
