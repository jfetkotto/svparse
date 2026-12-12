// lrm: 8.19
// expect: error
// kind: semantic
// error-line: 8
module m;
  class C; const int a = 1; endclass
  C c;
  initial begin c = new; c.a = 2; end
endmodule
