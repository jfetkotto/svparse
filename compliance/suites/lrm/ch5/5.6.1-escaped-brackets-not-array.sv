// lrm: 5.6.1 23.9
// expect: error
// kind: semantic
// error-line: 13
// An instance named "\g[0] " is not element 0 of an array g, so g[0] names
// nothing.
module sub;
  logic x;
endmodule
module top;
  sub \g[0] ();
  logic y;
  assign y = g[0].x;
endmodule
