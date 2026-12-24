// lrm: 22.5.1 5.6.1
// expect: pass
// `` delimits lexical tokens in an escaped identifier of the macro text too, so
// a formal argument beside it is substituted.
`define VAR(NAME, VALUE) localparam int \v_``NAME = VALUE;
`define WHOLE(NAME, VALUE) localparam int \NAME = VALUE;
module top;
  `VAR(a, 1)
  `VAR(b, 2)
  `WHOLE(c, 3)
  if (v_a != 1) $error("v_a is %0d", v_a);
  if (\v_b != 2) $error("v_b is %0d", v_b);
  if (c != 3) $error("c is %0d", c);
endmodule
