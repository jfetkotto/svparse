// lrm: 7.4.2
// expect: pass
// An array of 16777216 (2^24) elements, which an implementation shall allow,
// is given a value by an assignment pattern (LRM 10.9.1), as one dimension or
// as several.
module m (input logic [23:0] a, input logic [11:0] r, input logic [11:0] c,
          output logic [7:0] q, output logic [7:0] p);
  logic [7:0] mem [16777216];
  logic [7:0] grid [4096][4096];
  initial begin
    mem = '{default: 8'h5};
    grid = '{default: '{default: 8'h6}};
  end
  assign q = mem[a];
  assign p = grid[r][c];
endmodule
