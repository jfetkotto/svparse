// lrm: 11.4.14.3
// expect: error
// kind: semantic
// error-line: 8
module m;
  int a, b;
  wire [31:0] j;
  assign j = {>>{a, b}};
endmodule
