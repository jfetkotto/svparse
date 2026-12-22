// lrm: 26.3 13.5
// expect: error
// kind: semantic
// error-line: 11
// The call in the method is bound to the method's own variable f, declared
// below it (LRM 26.3), not to the function f of the compilation unit. Only a
// task or function is called (LRM 13.5).
function int f(int a); return a; endfunction
class C;
  function int m();
    int y = f(1);
    int f;
    f = y;
    return f;
  endfunction
endclass
module top;
  C c = new;
  int y;
  initial y = c.m();
endmodule
