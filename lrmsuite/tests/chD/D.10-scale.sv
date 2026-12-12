// lrm: D.10 D.1
// expect: pass
// $scale converts a time from another module's unit.
module m;
  wire w;
  integer n;
  reg [7:0] mem [0:3];
  initial begin
    n = $scale(m);
  end
endmodule
