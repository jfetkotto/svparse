// lrm: 6.20.1
// expect: pass
// Without a parameter port list, parameter declarations are items of the module.
module m (input logic clk);
  parameter A = 1, B = 2;
  parameter int C = A + B;
  if (C != 3) $error("sum");
endmodule
