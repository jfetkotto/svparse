// lrm: 19.3
// expect: error
// kind: syntax
// error-line: 7
module m (input logic a);
  covergroup cg; coverpoint a;
endmodule
