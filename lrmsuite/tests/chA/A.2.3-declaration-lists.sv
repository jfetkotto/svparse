// lrm: A.2.3
// expect: pass
// A declaration may list several names, each with its own dimensions and
// initializer.
module m;
  wire a = 1'b0, b, c = 1'b1;
  logic x = 0, y [3] = '{1, 2, 3}, z [2:0];
  genvar g1, g2;
  event e1, e2;
endmodule
