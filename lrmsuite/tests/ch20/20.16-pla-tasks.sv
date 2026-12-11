// lrm: 20.16 20.16.1 20.16.2 20.16.3 20.16.4
// expect: pass
module m;
  reg [1:3] mem [0:3];
  reg [1:3] a1, a2;
  reg [1:4] b;
  initial begin
    $async$and$array(mem, a1, b);
    $sync$or$plane(mem, a1, b);
    $async$nand$array(mem, a1, b);
    $sync$nor$plane(mem, a1, b);
  end
endmodule
