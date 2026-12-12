// lrm: 19.6
// expect: error
// kind: syntax
// error-line: 6
module m (input logic [3:0] a);
  covergroup cg; ca: coverpoint a; cross ca; endgroup
endmodule
