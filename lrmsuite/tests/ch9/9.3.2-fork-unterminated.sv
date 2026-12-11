// lrm: 9.3.2
// expect: error
// kind: syntax
module m;
  int x;
  initial fork x = 1;
endmodule
