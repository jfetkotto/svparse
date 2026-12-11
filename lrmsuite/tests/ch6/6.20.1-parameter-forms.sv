// lrm: 6.20.1 6.20.2
// expect: pass
module m #(parameter int A = 1, parameter B = 2, parameter [7:0] C = 3,
           parameter signed D = -1, int E = 5, parameter type T = byte)
          (input logic clk);
  parameter F = 6;
  localparam G = A + B;
  if (A != 1 || B != 2 || C != 3 || E != 5 || F != 6 || G != 3) $error("values");
  if ($bits(T) != 8) $error("type parameter");
  if (D >= 0) $error("signed");
endmodule
