// lrm: 6.19 6.24.1
// expect: pass
// A value is evaluated in the context of a cast to the base type, which gives
// what a variable of that type holds after being assigned the expression.
module top;
  typedef enum longint {A = -1, B = 1 << 40, C} t;
  if (A != -1 || A[63:32] != 32'hffff_ffff) $error("A = %h", A);
  if (C != 64'h100_0000_0001) $error("C = %h", C);
  enum logic [7:0] {D = 4'hf + 4'h1, E} v;
  if (E != 17) $error("E = %0d", E);
endmodule
