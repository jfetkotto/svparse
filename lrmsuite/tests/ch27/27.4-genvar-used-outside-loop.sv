// lrm: 27.4
// expect: error
// kind: semantic
// error-line: 8
module m;
  genvar i;
  wire [3:0] w;
  assign w = i;
endmodule
