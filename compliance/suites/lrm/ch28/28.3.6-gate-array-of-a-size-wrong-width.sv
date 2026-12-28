// lrm: 28.3.6
// expect: error
// kind: semantic
// error-line: 7
module m;
  wire [3:0] o, i;
  and g [3] (o, i, 1'b1);
endmodule
