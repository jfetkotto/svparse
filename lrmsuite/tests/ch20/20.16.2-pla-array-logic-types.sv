// lrm: 20.16.2 20.16
// expect: pass
// The logic of a PLA array is and, or, nand or nor.
module m;
  reg [1:3] mem [1:4];
  reg [1:3] a;
  reg [1:4] b;
  initial begin
    $async$and$array(mem, a, b);
    $async$or$array(mem, a, b);
    $async$nand$array(mem, a, b);
    $async$nor$array(mem, a, b);
  end
endmodule
