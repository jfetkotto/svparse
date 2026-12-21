// lrm: 13.5 23.8
// expect: error
// kind: semantic
// error-line: 12
// o.l, found upward from child (LRM 23.8), is an instance: only a task or
// function is called (Syntax 13-3, tf_call).
module leaf; endmodule
module other;
  leaf l ();
endmodule
module child;
  initial o.l(1);
endmodule
module top;
  other o ();
  child c ();
endmodule
