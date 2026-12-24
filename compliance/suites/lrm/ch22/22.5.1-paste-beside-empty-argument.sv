// lrm: 22.5.1
// expect: pass
// An empty actual argument is substituted by nothing, and `` removes no white
// space: what follows the argument stays a token of its own.
`define DECL(suffix, name) localparam int``suffix name = 1;
module top;
  `DECL(, a)
  if (a != 1) $error("a is %0d", a);
endmodule
