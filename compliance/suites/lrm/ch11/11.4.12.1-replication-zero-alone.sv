// lrm: 11.4.12.1
// expect: error
// kind: semantic
// error-line: 8
// A zero replication is legal only inside a larger concatenation.
module m;
  logic [7:0] v;
  initial v = {0{1'b1}};
endmodule
