// lrm: 18.5
// expect: error
// kind: semantic
module m;
  int a;
  constraint c { a > 0; }
endmodule
