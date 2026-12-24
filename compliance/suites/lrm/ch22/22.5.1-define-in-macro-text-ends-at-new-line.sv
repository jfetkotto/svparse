// lrm: 22.5.1
// expect: pass
// A backslash-newline in macro text is a new line in the expansion, which ends
// the text of a macro defined there, wherever its tokens were written.
`define OUTER(n) \
  `define INNER(x) (x + n) \
  `define TWO `INNER(2) * `INNER(3) \
  localparam int P = `INNER(1) + `TWO;
module top;
  `OUTER(4)
  if (P != 47) $error("P is %0d", P);
endmodule
