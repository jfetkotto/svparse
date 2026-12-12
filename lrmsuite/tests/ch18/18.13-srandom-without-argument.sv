// lrm: 18.13.3
// expect: error
// kind: semantic
// error-line: 8
module m;
  class C; endclass
  C c;
  initial c.srandom();
endmodule
