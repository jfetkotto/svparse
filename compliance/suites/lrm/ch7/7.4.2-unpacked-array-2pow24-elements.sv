// lrm: 7.4.2
// expect: pass
// An implementation may limit the size of an array but shall allow at least
// 16777216 (2^24) elements, as one dimension or as several.
module m (input logic [23:0] a, input logic [11:0] r, input logic [11:0] c,
          input logic [7:0] d, output logic [7:0] q, output logic [7:0] p);
  logic [7:0] mem [0:16777215];
  logic [7:0] grid [4096][4096];
  always_comb begin
    mem[a] = d;
    grid[r][c] = d;
  end
  assign q = mem[a];
  assign p = grid[r][c];
  if ($size(mem) != 16777216 || $right(mem) != 16777215) $error("one dimension");
  if ($bits(mem) != 134217728) $error("bits");
  if ($size(grid, 1) != 4096 || $size(grid, 2) != 4096) $error("two dimensions");
endmodule
