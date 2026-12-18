// lrm: 19.8
// expect: error
// kind: semantic
// error-line: 8
module m (input logic a);
  covergroup cg; coverpoint a; endgroup
  cg c = new;
  initial c.nosuch();
endmodule
