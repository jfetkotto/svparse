// lrm: 23.6 23.4
// expect: error
// kind: semantic
// error-line: 12
// The instance of n is called u, so d has no scope called n.
module d;
  module n;
    int y;
  endmodule
  n u();
  initial $root.d.u.y = 1;
  initial $root.d.n.y = 1;
endmodule
