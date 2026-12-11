// lrm: 6.24.2
// expect: error
// kind: semantic
module m;
  int i;
  initial void'($cast(i));
endmodule
