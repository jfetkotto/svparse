// lrm: 13.5.5
// expect: error
// kind: semantic
// error-line: 10
// Empty parentheses are optional for void functions, tasks and class methods,
// not for a non-void function outside a class.
module m;
  function int f(); return 1; endfunction
  int n;
  initial n = f;
endmodule
