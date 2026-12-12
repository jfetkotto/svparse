// lrm: 8.6 13.5
// expect: error
// kind: semantic
// error-line: 9
module m;
  class C; function int f(int a); return a; endfunction endclass
  C c;
  int n;
  initial n = c.f(1, 2);
endmodule
