// lrm: 26.2 13.5
// expect: error
// kind: semantic
// error-line: 10
// The package variable f is declared below the call, so it is not yet declared
// there (LRM 6.5) and the call reaches the function f of the compilation unit
// (LRM 23.8.1), which a package shall not refer to (LRM 26.2).
function int f(int a); return a; endfunction
package p;
  function int g(); return f(1); endfunction
  int f;
endpackage
module m;
  int y;
  initial y = p::g() + p::f;
endmodule
