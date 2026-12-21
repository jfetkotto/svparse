// lrm: 23.8.1 13.5
// expect: error
// kind: semantic
// error-line: 9
// The function found upward is called with more arguments than it has
// formals.
module child;
  int n;
  initial n = f(1, 2);
endmodule
module top;
  function automatic int f(int x); return x; endfunction
  child c ();
endmodule
