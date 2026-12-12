// lrm: 8.25.1
// expect: error
// kind: semantic
// error-line: 9
// Without #() a parameterized class cannot be the scope.
module m;
  class C #(int N = 2); static function int f(); return N; endfunction endclass
  int x;
  initial x = C::f();
endmodule
