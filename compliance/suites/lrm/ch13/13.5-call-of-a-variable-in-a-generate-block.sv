// lrm: 13.5 27.5
// expect: error
// kind: semantic
// error-line: 11
// g.v names a variable of the generate block g (LRM 27.5), not a task or
// function (Syntax 13-3).
module m;
  if (1) begin : g
    int v;
  end
  initial g.v(1);
endmodule
