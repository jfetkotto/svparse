// lrm: 5.6.1 23.8
// expect: error
// kind: semantic
// error-line: 7
// An instance named "\g[0] " is not an element of an array g, so the upward
// name g.y in a sibling finds nothing.
module leaf; logic q; assign q = g.y; endmodule
module sub;
  logic y;
endmodule
module top;
  sub \g[0] ();
  leaf l ();
endmodule
