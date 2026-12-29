// lrm: 23.6
// expect: error
// kind: semantic
// error-line: 11
// $root says where the name begins, and the implicit instance n has no x.
module d;
  module n;
    int y;
  endmodule
  initial $root.d.n.y = 1;
  initial $root.d.n.x = 1;
endmodule
