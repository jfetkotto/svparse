// lrm: 13.4.1 23.8
// expect: error
// kind: semantic
// error-line: 12
// o.vf, found upward from child (LRM 23.8), is a void function: its call has
// no value to assign.
module other;
  function void vf(int a); endfunction
endmodule
module child;
  int n;
  initial n = o.vf(1);
endmodule
module top;
  other o ();
  child c ();
endmodule
