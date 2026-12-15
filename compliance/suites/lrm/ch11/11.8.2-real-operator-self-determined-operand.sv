// lrm: 11.8.2 11.8
// expect: pass
// When an operator's result is real, an operand that is not real is evaluated
// self-determined and only then converted, so 3/2 is still integer division.
module m;
  localparam real R = 1.0 + 3 / 2;
  if (R != 2.0) $error("1.0 + 3/2 is %f", R);
endmodule
