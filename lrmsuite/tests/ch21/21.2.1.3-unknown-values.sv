// lrm: 21.2.1.3 21.2.1
// expect: pass
// x and z print as x or z, or X and Z when only some bits are unknown.
module m;
  int i = 5;
  logic [7:0] v = 8'h41;
  initial begin
    $display("%b %h %d", 8'bx1z0_0000, 8'hxz, 8'bx);
  end
endmodule
