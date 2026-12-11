// lrm: 5.7.1
// expect: error
// kind: syntax
// A plus or minus between the base format and the number is illegal.
module m;
  logic [7:0] a = 8'h -1;
endmodule
