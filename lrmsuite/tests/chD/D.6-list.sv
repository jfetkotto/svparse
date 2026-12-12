// lrm: D.6 D.1
// expect: pass
// $list lists the source of a scope.
module m;
  wire w;
  integer n;
  reg [7:0] mem [0:3];
  initial begin
    $list;
    $list(m);
  end
endmodule
