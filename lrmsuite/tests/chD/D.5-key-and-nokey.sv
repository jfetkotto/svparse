// lrm: D.5 D.1
// expect: pass
// $key and $nokey start and stop the key file.
module m;
  wire w;
  integer n;
  reg [7:0] mem [0:3];
  initial begin
    $key;
    $key("k");
    $nokey;
  end
endmodule
