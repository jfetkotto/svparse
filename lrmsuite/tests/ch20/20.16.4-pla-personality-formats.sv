// lrm: 20.16.4 20.16
// expect: pass
// The array format reads 1 and 0 per input; the plane format also has ? and z.
module m;
  reg [1:3] mem [1:4];
  reg [1:3] a;
  reg [1:4] b;
  initial begin
    mem[1] = 3'b10?;
    $async$and$plane(mem, a, b);
  end
endmodule
