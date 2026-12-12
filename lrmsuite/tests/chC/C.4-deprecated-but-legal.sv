// lrm: C.4
// expect: pass
// Constructs identified for deprecation are still legal source.
module sub #(parameter int P = 1) (); endmodule
module m;
  sub u ();
  defparam u.P = 2;
endmodule
