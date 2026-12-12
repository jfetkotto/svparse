// lrm: 19.5.5
// expect: error
// kind: semantic
// error-line: 6
module m (input logic [3:0] v);
  covergroup cg; coverpoint v { ignore_bins ig = default; } endgroup
endmodule
