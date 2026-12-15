// lrm: 9.3.2
// expect: error
// kind: syntax
// error-line: 7 8
module m;
  int x;
  initial fork x = 1;
endmodule
