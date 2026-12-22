// lrm: 13.5 7.12
// expect: error
// kind: semantic
// error-line: 14
// g[1].v names a variable in one iteration of the loop generate g, inside the
// with clause of an array reduction method (LRM 7.12): only a task or
// function is called (LRM 13.5, Syntax 13-3).
module m;
  for (genvar i = 0; i < 2; i++) begin : g
    int v;
  end
  int q [$], x;
  initial begin
    x = q.sum() with (item + g[1].v(1));
  end
endmodule
