// lrm: 19.7
// expect: error
// kind: semantic
// error-line: 6
module m (input logic [3:0] a);
  covergroup cg; type_option.per_instance = 1; coverpoint a; endgroup
endmodule
