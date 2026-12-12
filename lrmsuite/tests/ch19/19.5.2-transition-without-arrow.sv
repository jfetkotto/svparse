// lrm: 19.5.2
// expect: error
// kind: syntax
// error-line: 6
module m (input logic [3:0] v);
  covergroup cg; coverpoint v { bins t = (1 2); } endgroup
endmodule
