// lrm: 19.3
// expect: error
// kind: syntax
module m (input logic a);
  covergroup cg; coverpoint a;
endmodule
