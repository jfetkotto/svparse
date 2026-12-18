// lrm: 11.2.1
// expect: pass
module m;
  parameter int P = 4;
  localparam int A = P * 2 + 1;
  localparam int B = $clog2(P);
  localparam int C = P > 3 ? 10 : 20;
  localparam int D = {P{1'b1}} + 0;
  localparam int E = $bits(int) / 8;
  if (A != 9 || B != 2 || C != 10 || E != 4) $error("constants");
endmodule
