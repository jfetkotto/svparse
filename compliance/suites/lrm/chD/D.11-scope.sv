// lrm: D.11 D.1
// expect: pass
// $scope sets the interactive scope.
module m;
  wire w;
  integer n;
  reg [7:0] mem [0:3];
  initial begin
    $scope(m);
  end
endmodule
