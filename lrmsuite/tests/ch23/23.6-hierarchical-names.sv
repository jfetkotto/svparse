// lrm: 23.6 23.7
// expect: pass
module sub; logic x; sub2 s2 (); endmodule
module sub2; logic y; endmodule
module top;
  sub u ();
  logic r;
  initial begin
    r = u.x;
    r = u.s2.y;
    u.x = 1;
    r = top.u.x;
    r = $root.top.u.x;
    r = top.r;
  end
  wire r2;
  assign r2 = u.s2.y;
endmodule
