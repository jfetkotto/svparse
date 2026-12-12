// lrm: D.13 D.1
// expect: pass
// $showvars reports the status of variables.
module m;
  wire w;
  integer n;
  reg [7:0] mem [0:3];
  initial begin
    $showvars;
    $showvars(n);
  end
endmodule
