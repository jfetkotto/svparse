// lrm: D.8 D.1
// expect: pass
// $reset restarts simulation; $reset_count and $reset_value report on it.
module m;
  wire w;
  integer n;
  reg [7:0] mem [0:3];
  initial begin
    $reset;
    $reset(0, 0, 0);
    n = $reset_count;
    n = $reset_value;
  end
endmodule
