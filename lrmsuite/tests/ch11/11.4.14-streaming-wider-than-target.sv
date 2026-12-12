// lrm: 11.4.14
// expect: error
// kind: semantic
// error-line: 8
module m;
  logic [7:0] a;
  logic [3:0] w;
  initial w = {>> {a}};
endmodule
