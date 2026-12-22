// lrm: 26.3 13.5
// expect: error
// kind: semantic
// error-line: 12
// For a function or task call all the locally visible identifiers to the end
// of the current scope are searched, and a match binds the call (LRM 26.3):
// the variable f declared below, not the function f of the compilation unit,
// which is searched last. Only a task or function is called (LRM 13.5).
function int f(int a); return a; endfunction
module m;
  int x;
  initial x = f(1);
  int f;
  assign f = x;
endmodule
