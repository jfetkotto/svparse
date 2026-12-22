// lrm: 13.5
// expect: error
// kind: semantic
// error-line: 9
// v is a variable: only a task or function is called (Syntax 13-3, tf_call
// names a tf_identifier).
module m;
  int v;
  initial v(1);
endmodule
