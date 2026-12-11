// lrm: 11.4.2
// expect: error
// kind: semantic
module m;
  int a, b;
  assign b = a++;
endmodule
