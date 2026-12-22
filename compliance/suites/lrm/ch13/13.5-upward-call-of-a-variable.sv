// lrm: 13.5 23.8
// expect: error
// kind: semantic
// error-line: 11
// o.v, found upward from child (LRM 23.8), is a variable: only a task or
// function is called (Syntax 13-3, tf_call).
module other;
  int v;
endmodule
module child;
  initial o.v(1);
endmodule
module top;
  other o ();
  child c ();
endmodule
