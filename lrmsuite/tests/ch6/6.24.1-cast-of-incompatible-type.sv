// lrm: 6.24.1 6.22.5
// expect: error
// kind: semantic
module m;
  class C; endclass
  C h;
  int i;
  initial i = int'(h);
endmodule
