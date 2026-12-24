// lrm: 22.5.1
// expect: pass
// A macro use in macro text or in an argument is replaced by its text there, so
// the text of the macro is not split at it.
`define F foo
`define M _v
`define ID(x) x
`define N 5
`define NAME `F`M
`define DECL(n) localparam int n = 1`N;
`define START init`ID(ial)
module top;
  `DECL(`NAME)
  `DECL(`ID(bar)_k)
  if (foo_v != 15) $error("foo_v is %0d", foo_v);
  if (bar_k != 15) $error("bar_k is %0d", bar_k);
  int a;
  `START a = 1;
endmodule
