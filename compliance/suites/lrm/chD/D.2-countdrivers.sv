// lrm: D.2 D.1
// expect: pass
// $countdrivers reports how many drivers a net has.
module m;
  wire w;
  integer n;
  reg [7:0] mem [0:3];
  initial begin
    n = $countdrivers(w, n, n, n, n, n);
  end
endmodule
