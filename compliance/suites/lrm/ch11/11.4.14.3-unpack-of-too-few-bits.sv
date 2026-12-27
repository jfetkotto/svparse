// lrm: 11.4.14.3
// expect: error
// kind: semantic
// error-line: 7
module m;
  int a, b, c;
  initial {>>{a, b, c}} = 23'b1;
endmodule
