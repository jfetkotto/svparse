// lrm: 11.4.3
// expect: pass
module m;
  localparam int A = 1 ** -3;
  localparam int B = (-1) ** -3;
  localparam int C = (-1) ** -2;
  localparam int D = 2 ** -2;
  if (A != 1 || B != -1 || C != 1 || D != 0) $error("power table");
endmodule
