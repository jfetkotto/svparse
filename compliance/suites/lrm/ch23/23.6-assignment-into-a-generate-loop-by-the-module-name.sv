// lrm: 23.6, 10.4
// expect: pass
module a;
  for (genvar i = 0; i < 2; i++) begin : g
    int x, v [2];
  end
  initial begin
    a.g[0].x = 1;
    {a.g[1].x, a.g[0].v[1]} = '1;
  end
endmodule
module m;
  a u ();
  initial m.u.g[1].x = 2;
endmodule
