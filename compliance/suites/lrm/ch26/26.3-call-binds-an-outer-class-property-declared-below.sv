// lrm: 26.3 13.5
// expect: error
// kind: semantic
// error-line: 11
// The call in the method of the nested class I is bound to the static property
// f of the enclosing class C, declared below (LRM 26.3, 8.23), before the
// compilation unit is searched. Only a task or function is called (LRM 13.5).
function int f(int a); return a; endfunction
class C;
  class I;
    function int m(); return f(1); endfunction
  endclass
  static int f;
endclass
module top;
  C::I i = new;
  int y;
  initial y = i.m() + C::f;
endmodule
