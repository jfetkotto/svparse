// lrm: 26.3 13.5
// expect: error
// kind: semantic
// error-line: 10
// The call in the static method is bound to the static property f of its
// class, declared below (LRM 26.3), not to the function f of the compilation
// unit. Only a task or function is called (LRM 13.5).
function int f(int a); return a; endfunction
class C;
  static function int m(); return f(1); endfunction
  static int f;
endclass
module top;
  int y;
  initial y = C::m() + C::f;
endmodule
