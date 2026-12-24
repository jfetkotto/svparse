// lrm: 22.5.1
// expect: pass
// A macro usage in an actual argument is expanded only after substitution into
// the outer macro text, where `` delimits it from the tokens beside it.
`define PREFIX generic
`define EXPAND(prefix, name) prefix``_``name
`define NAME(n) `EXPAND(`PREFIX, n)
`define SUFFIXED(name, suffix) name``_``suffix
`define ID(x) x
module generic_and2; endmodule
module and2_generic; endmodule
module top;
  `NAME(and2) u();
  `SUFFIXED(and2, `PREFIX) v();
  `EXPAND(`ID(generic), and2) w();
endmodule
