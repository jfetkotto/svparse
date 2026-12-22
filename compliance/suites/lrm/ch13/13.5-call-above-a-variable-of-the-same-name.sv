// lrm: 13.5 23.8.1
// expect: pass
// The variable f is declared below the call, so it is not yet declared there
// (LRM 6.5): the call reaches the function f of the compilation unit (LRM
// 23.8.1), which a call may name before its declaration.
function int f(int a); return a + 1; endfunction
module m;
  int x;
  localparam int P = f(1);
  if (P != 2) $error("f(1) is the function of the compilation unit");
  initial x = f(1);
  int f;
  assign f = x;
endmodule
