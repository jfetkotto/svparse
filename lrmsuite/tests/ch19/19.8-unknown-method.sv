// lrm: 19.8
// expect: error
// kind: semantic
module m (input logic a);
  covergroup cg; coverpoint a; endgroup
  cg c = new;
  initial c.nosuch();
endmodule
