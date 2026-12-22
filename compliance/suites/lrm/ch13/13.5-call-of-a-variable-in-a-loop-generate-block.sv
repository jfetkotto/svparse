// lrm: 13.5 27.4
// expect: error
// kind: semantic
// error-line: 11
// g[1].v names a variable in one iteration of the loop generate g (LRM
// 27.4), not a task or function (Syntax 13-3).
module m;
  for (genvar i = 0; i < 2; i++) begin : g
    int v;
  end
  initial g[1].v(1);
endmodule
