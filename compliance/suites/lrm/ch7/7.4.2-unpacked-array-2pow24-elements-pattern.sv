// lrm: 7.4.2
// expect: pass
// An array of 16777216 (2^24) elements, which an implementation shall allow,
// is given a value by an assignment pattern (LRM 10.9.1), one for each
// dimension.
module m (input logic [11:0] r, input logic [11:0] c, output logic [7:0] p);
  logic [7:0] grid [4096][4096];
  initial grid = '{default: '{default: 8'h6}};
  assign p = grid[r][c];
endmodule
