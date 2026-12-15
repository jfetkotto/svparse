
module top;
  int x = 5;
  logic z1, z2, z3, z4;
  assign z1 = x matches 5 ? 0 : 2;
  initial z2 = x matches 5 ? 0 : 2;
  assign z3 = x matches .* ? 0 : 2;
  assign z4 = x matches 5 &&& x == 5 ? 0 : 2;
endmodule
