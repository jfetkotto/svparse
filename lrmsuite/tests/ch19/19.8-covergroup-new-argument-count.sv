// lrm: 19.3
// expect: error
// kind: semantic
module m (input logic a);
  covergroup cg (int n); coverpoint a; endgroup
  cg c = new;
endmodule
