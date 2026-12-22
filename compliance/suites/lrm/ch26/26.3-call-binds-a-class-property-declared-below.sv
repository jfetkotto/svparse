// lrm: 26.3 13.5
// expect: error
// kind: semantic
// error-line: 10
// The call in the method is bound to the property f of its class, declared
// below the method (LRM 26.3), not to the function f of the compilation unit.
// Only a task or function is called (LRM 13.5).
function int f(int a); return a; endfunction
class C;
  function int m(); return f(1); endfunction
  int f;
endclass
module top;
  C c = new;
  int y;
  initial y = c.m() + c.f;
endmodule
