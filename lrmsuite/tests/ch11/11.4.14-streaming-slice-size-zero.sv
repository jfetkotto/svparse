// lrm: 11.4.14
// expect: error
// kind: semantic
// error-line: 7
module m;
  logic [7:0] a, w;
  initial w = {<< 0 {a}};
endmodule
