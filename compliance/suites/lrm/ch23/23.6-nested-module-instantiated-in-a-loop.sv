// lrm: 23.6 23.4 27.4
// expect: error
// kind: semantic
// error-line: 12
// inner is instantiated in the loop, so no instance is called inner.
module top;
  module inner;
    int x;
  endmodule
  for (genvar i = 0; i < 2; i++) begin : g inner u (); end
  initial g[0].u.x = 1;
  initial inner.x = 1;
endmodule
