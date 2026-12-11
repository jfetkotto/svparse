// lrm: 19.6
// expect: error
// kind: semantic
module m (input logic [3:0] a);
  covergroup cg; coverpoint a; cross a, nosuch; endgroup
endmodule
