// lrm: 23.8.1 23.8
// expect: error
// kind: semantic
// error-line: 12
// Only the modules enclosing the instance are searched, not the instances
// beside it (LRM 23.8): f of the sibling a is not found from b.
module a;
  function automatic int f(int x); return x; endfunction
endmodule
module b;
  int n;
  initial n = f(1);
endmodule
module top;
  a ua ();
  b ub ();
endmodule
