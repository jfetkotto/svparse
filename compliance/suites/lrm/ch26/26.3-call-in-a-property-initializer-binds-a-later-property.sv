// lrm: 26.3 13.5
// expect: error
// kind: semantic
// error-line: 10
// The call in the initializer of property x is bound to the property f of
// the class declared below it (LRM 26.3), not to the function f of the
// compilation unit. Only a task or function is called (LRM 13.5).
function int f(int a); return a; endfunction
class C;
  int x = f(1);
  int f;
endclass
module top;
  C c = new;
  int y;
  initial y = c.x + c.f;
endmodule
