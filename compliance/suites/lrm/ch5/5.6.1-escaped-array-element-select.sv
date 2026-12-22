// lrm: 5.6.1 23.6
// expect: pass
// An element of an array declared escaped is selected with either spelling of
// the array's name, and an instance named "\h[0] " is reached by that one
// identifier.
module sub;
  logic x;
endmodule
module top;
  for (genvar i = 0; i < 2; i++) begin : \g
    logic w;
  end
  sub \u [1:0] ();
  sub \h[0] ();
  logic y;
  assign y = g[0].w ^ \g [1].w ^ u[0].x ^ \u [1].x ^ \h[0] .x;
endmodule
