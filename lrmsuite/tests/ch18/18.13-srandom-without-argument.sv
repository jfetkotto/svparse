// lrm: 18.13.3
// expect: error
// kind: semantic
module m;
  class C; endclass
  C c;
  initial c.srandom();
endmodule
