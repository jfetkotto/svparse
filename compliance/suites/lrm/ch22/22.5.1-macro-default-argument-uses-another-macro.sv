// lrm: 22.5.1
// expect: pass
// The default of a macro argument may use other macros, and an actual argument
// may use the macro itself; neither is a recursive expansion.
`define BASE 5
`define ADD(x, y = `BASE) ((x) + (y))
module m;
  localparam int A = `ADD(1);
  localparam int B = `ADD(1, 2);
  localparam int C = `ADD(`ADD(1), `ADD(2));
  if (A != 6) $error("A is %0d", A);
  if (B != 3) $error("B is %0d", B);
  if (C != 13) $error("C is %0d", C);
endmodule
