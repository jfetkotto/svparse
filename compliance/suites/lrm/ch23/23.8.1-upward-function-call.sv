// lrm: 23.8.1 26.3
// expect: pass
// A function that no scope around the call declares is looked for in the
// modules above the instance (LRM 26.3: the search continues with the upward
// resolution of LRM 23.8.1): f is found in top, in an expression, a variable
// initialiser and a continuous assignment of child.
module child;
  int a;
  int b = f(2);
  wire [31:0] w = f(3);
  initial a = f(1) + b + w;
endmodule
module top;
  function automatic int f(int x); return x + 1; endfunction
  child c ();
endmodule
