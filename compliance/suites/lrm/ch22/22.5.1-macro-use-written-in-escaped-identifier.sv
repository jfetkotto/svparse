// lrm: 22.5.1 5.6.1
// expect: pass
// `` delimits lexical tokens in an escaped identifier of the macro text, so a
// formal and a macro use written after one are both substituted there.
`define SFX _q
`define PLUS(a, b) a+b
`define DECL(n, v) localparam int \i_``n```SFX = v;
`define BITS(n, v) localparam int \i_``n``[0]`SFX = v;
`define SUM(n, v) localparam int \i_``n```PLUS(1,2) = v;
module top;
  `DECL(a, 1)
  `DECL(b, 2)
  `BITS(a, 3)
  `BITS(b, 4)
  `SUM(a, 5)
  `SUM(b, 6)
  if (i_a_q != 1 || i_b_q != 2) $error("a use after a formal");
  if (\i_a[0]_q != 3 || \i_b[0]_q != 4) $error("text between them");
  if (\i_a1+2 != 5 || \i_b1+2 != 6) $error("a use with arguments");
endmodule
