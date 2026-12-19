// lrm: 5.6.1 23.8
// expect: error
// kind: semantic
// error-line: 13
// "\g[0] " is one identifier; it does not name element 0 of the instance
// array g.
module sub;
  logic x;
endmodule
module top;
  sub g[1:0] ();
  logic y;
  assign y = \g[0] .x;
endmodule
