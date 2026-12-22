// lrm: 26.3 13.5
// expect: error
// kind: semantic
// error-line: 11
// The call in the program is bound to its variable f, declared below (LRM
// 26.3), before the compilation unit is searched. Only a task or function is
// called (LRM 13.5).
function int f(int a); return a; endfunction
program p;
  int x;
  initial x = f(1);
  int f;
  initial f = x;
endprogram
