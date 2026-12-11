// lrm: 23.2.3
// expect: pass
// A parameter with no default is legal if every instance gives a value.
module sub #(parameter int P) (); endmodule
module m; sub #(.P(1)) u (); endmodule
