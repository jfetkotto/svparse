// lrm: 10.3.2
// expect: error
// kind: semantic
// A continuous assignment to a variable needs a constant index.
module m;
  logic [3:0] v;
  int i;
  assign v[i] = 1'b0;
endmodule
