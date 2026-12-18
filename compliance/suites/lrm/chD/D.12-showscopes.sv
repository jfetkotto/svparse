// lrm: D.12 D.1
// expect: pass
// $showscopes lists the scopes below the current one.
module m;
  wire w;
  integer n;
  reg [7:0] mem [0:3];
  initial begin
    $showscopes;
    $showscopes(1);
  end
endmodule
