// lrm: 8.23
// expect: error
// kind: semantic
// "::" names a class or package, not a variable.
module m;
  class C; static int n; endclass
  C c;
  int x;
  initial x = c::n;
endmodule
