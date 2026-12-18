// lrm: 10.6.2
// expect: error
// kind: semantic
// error-line: 7
module m;
  logic x; logic [3:0] v;
  initial force {x, v[0]} = 2;
endmodule
