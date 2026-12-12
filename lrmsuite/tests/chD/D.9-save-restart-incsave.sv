// lrm: D.9 D.1
// expect: pass
// $save, $restart and $incsave save and restore the simulation.
module m;
  wire w;
  integer n;
  reg [7:0] mem [0:3];
  initial begin
    $save("chk");
    $restart("chk");
    $incsave("inc");
  end
endmodule
