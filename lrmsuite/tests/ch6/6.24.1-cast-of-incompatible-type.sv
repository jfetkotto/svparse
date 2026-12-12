// lrm: 6.24.1 6.22.5
// expect: error
// kind: semantic
// error-line: 9
module m;
  class C; endclass
  C h;
  int i;
  initial i = int'(h);
endmodule
