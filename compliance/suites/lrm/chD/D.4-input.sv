// lrm: D.4 D.1
// expect: pass
// $input reads commands from a file.
module m;
  wire w;
  integer n;
  reg [7:0] mem [0:3];
  initial begin
    $input("file.txt");
  end
endmodule
