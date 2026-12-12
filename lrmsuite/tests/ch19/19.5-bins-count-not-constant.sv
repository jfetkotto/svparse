// lrm: 19.5.1
// expect: error
// kind: semantic
// error-line: 6
module m (input logic [3:0] v, input int n);
  covergroup cg; coverpoint v { bins b[n] = {[0:15]}; } endgroup
endmodule
