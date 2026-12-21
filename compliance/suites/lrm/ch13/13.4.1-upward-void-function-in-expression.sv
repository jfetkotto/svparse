// lrm: 13.4.1 23.8.1
// expect: error
// kind: semantic
// error-line: 9
// vf, found in top above the instance of child (LRM 23.8.1), is a void
// function: its call is a statement and has no value to assign.
module child;
  int n;
  initial n = vf(1);
endmodule
module top;
  function void vf(int a); endfunction
  child c ();
endmodule
