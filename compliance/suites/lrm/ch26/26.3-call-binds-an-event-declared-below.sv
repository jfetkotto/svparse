// lrm: 26.3 13.5
// expect: error
// kind: semantic
// error-line: 11
// The call is bound to the event f declared below it in the module (LRM
// 26.3), not to the function f of the compilation unit. Only a task or
// function is called (LRM 13.5).
function int f(int a); return a; endfunction
module m;
  int x;
  initial x = f(1);
  event f;
  initial -> f;
endmodule
