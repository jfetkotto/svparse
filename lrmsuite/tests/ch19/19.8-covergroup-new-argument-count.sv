// lrm: 19.3
// expect: error
// kind: semantic
// error-line: 7
module m (input logic a);
  covergroup cg (int n); coverpoint a; endgroup
  cg c = new;
endmodule
