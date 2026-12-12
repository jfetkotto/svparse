// lrm: A.2.5
// expect: pass
// Unpacked dimensions are ranges, sizes, [], [$], [$:N] or an index type.
module m;
  logic [7:0] mem [0:15];
  logic [3:0] v [2][3];
  int q [$], bq [$:5], d [], aa [string], w [*];
  logic [0:3] up;
endmodule
