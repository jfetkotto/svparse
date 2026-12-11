// lrm: A.2.3 A.2.4 A.2.5
// expect: pass
module m;
  wire a = 1'b0, b, c = 1'b1;
  logic x = 0, y [3] = '{1, 2, 3}, z [2:0];
  logic [3:0] v [2][3];
  int q [$] = '{}, d [] = '{1}, aa [string], w [*];
  int bounded [$:5];
  parameter int p [2] = '{1, 2};
  genvar g1, g2;
  event e1, e2;
  logic [7:0] mem [0:15];
  logic [0:3] up;
  logic [3:0] big [1:0][3:0];
endmodule
