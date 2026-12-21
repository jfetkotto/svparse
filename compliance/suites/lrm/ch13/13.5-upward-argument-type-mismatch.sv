// lrm: 13.5 23.8.1
// expect: error
// kind: semantic
// error-line: 10
// The argument of a call of f, found in top above the instance of child (LRM
// 23.8.1), is passed as an assignment to its string formal.
module child;
  struct { int a; } s;
  int n;
  initial n = f(s);
endmodule
module top;
  function int f(string a); return 0; endfunction
  child c ();
endmodule
