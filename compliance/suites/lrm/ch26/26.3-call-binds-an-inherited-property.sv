// lrm: 26.3 13.5
// expect: error
// kind: semantic
// error-line: 13
// The call in the method of D is bound to the property f that D inherits
// from B (LRM 8.13, 26.3), before the compilation unit is searched. Only a
// task or function is called (LRM 13.5).
function int f(int a); return a; endfunction
class B;
  int f;
endclass
class D extends B;
  function int m(); return f(1); endfunction
endclass
module top;
  D d = new;
  int y;
  initial y = d.m() + d.f;
endmodule
