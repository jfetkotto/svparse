// lrm: 20.9
// expect: pass
module m;
  logic [7:0] v;
  int n;
  if ($countbits(8'b1100_0000, 1'b1) != 2) $error("countbits");
  if ($countones(8'b1101_0000) != 3) $error("countones");
  if ($onehot(8'b0001_0000) != 1 || $onehot(8'b0011_0000) != 0) $error("onehot");
  if ($onehot0(8'b0) != 1) $error("onehot0");
  if ($isunknown(8'b000x_0000) != 1 || $isunknown(8'b0) != 0) $error("isunknown");
  initial begin
    n = $countbits(v, 1'b0, 1'b1);
    n = $countbits(v, 1'bx, 1'bz);
  end
endmodule
