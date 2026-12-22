// lrm: 5.6.1 23.6
// expect: pass
// Each component of a hierarchical name is matched with either spelling,
// generate blocks and their array elements included.
module sub;
  int \x ;
  int y;
endmodule
module m;
  sub \u ();
  sub v();
  int z;
  for (genvar i = 0; i < 2; i++) begin : \g
    int w;
  end
  if (1) begin : gen1
    logic q;
  end
  initial z = u.x + \u .\x + v.\y + \v .y + g[0].w + \g [1].\w + \gen1 .q;
endmodule
