// lrm: 19.5
// expect: error
// kind: semantic
// error-line: 6
module m (input logic [3:0] v);
  covergroup cg; coverpoint v { bins b = {1}; bins b = {2}; } endgroup
endmodule
