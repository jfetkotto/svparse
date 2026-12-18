// lrm: D.14 D.1
// expect: pass
// $sreadmemb and $sreadmemh load a memory from strings.
module m;
  wire w;
  integer n;
  reg [7:0] mem [0:3];
  initial begin
    $sreadmemb(mem, 0, 3, "0000_0001");
    $sreadmemh(mem, 0, 3, "ff");
  end
endmodule
