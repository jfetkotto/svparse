// lrm: 11.4.14.3
// expect: error
// kind: semantic
// error-line: 8
module m;
  logic [31:0] a;
  logic [15:0] w;
  initial w = ({<<{a}});
endmodule
