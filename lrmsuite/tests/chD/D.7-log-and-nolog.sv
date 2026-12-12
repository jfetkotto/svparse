// lrm: D.7 D.1
// expect: pass
// $log and $nolog start and stop the log file.
module m;
  wire w;
  integer n;
  reg [7:0] mem [0:3];
  initial begin
    $log;
    $log("x.log");
    $nolog;
  end
endmodule
