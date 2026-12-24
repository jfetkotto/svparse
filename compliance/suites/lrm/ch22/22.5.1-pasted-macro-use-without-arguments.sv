// lrm: 22.5.1
// expect: error
// kind: syntax
// error-line: 8 11
// `` ends the usage of P, which needs its argument list.
`define P(x) x
`define P_a(x) x
`define J(name) `P``_``name(3)
module top;
  int n;
  initial n = `J(a);
endmodule
