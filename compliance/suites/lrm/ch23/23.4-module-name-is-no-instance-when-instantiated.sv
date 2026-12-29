// lrm: 23.4 23.6
// expect: error
// kind: semantic
// error-line: 12
// inner is instantiated, so there is no instance called inner.
module top;
  module inner;
    int x;
  endmodule
  inner u ();
  initial u.x = 1;
  initial inner.x = 1;
endmodule
