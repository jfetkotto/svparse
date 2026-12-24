// lrm: 22.5.1
// expect: pass
// A formal argument is used in the macro text as an identifier is, so `x is a
// usage of the macro the actual argument names, with whatever follows the name.
`define P 4
`define Q(n) (n + 1)
`define x 9
`define USE(x) `x
`define CALL(x) `x(3)
`define DEF(x = P) `x
module top;
  if (`USE(P) != 4) $error("a usage named by a formal");
  if (`CALL(Q) != 4) $error("its arguments in the macro text");
  if (`USE(Q(5) + P(1)) != 6 + P(1)) $error("the actual argument is more than the name");
  if (`DEF() != 4) $error("a usage named by a default");
  function automatic int P(int n); return n; endfunction
endmodule
