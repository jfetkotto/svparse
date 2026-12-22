// lrm: 23.8.1
// expect: error
// kind: semantic
// error-line: 9
// The call is resolved from each instance of child: under p1 it finds t,
// under p2 nothing, so it cannot be resolved there.
module child;
  int n;
  initial t(n);
endmodule
module p1;
  task automatic t(input int v); endtask
  child c ();
endmodule
module p2;
  child c ();
endmodule
module top;
  p1 a ();
  p2 b ();
endmodule
