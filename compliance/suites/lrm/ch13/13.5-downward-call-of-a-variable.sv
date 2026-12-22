// lrm: 13.5 23.6
// expect: error
// kind: semantic
// error-line: 12
// o.v names the variable v of the instance o (LRM 23.6): only a task or
// function is called (Syntax 13-3, hierarchical_tf_identifier).
module other;
  int v;
endmodule
module top;
  other o ();
  initial o.v(1);
endmodule
