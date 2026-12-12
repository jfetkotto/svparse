// lrm: D.3 D.1
// expect: pass
// $getpattern reads a memory word into a set of scalars.
module m;
  wire w;
  integer n;
  reg [7:0] mem [0:3];
  initial begin
    $getpattern(mem[0]);
  end
endmodule
