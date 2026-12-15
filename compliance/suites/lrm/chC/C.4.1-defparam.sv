// lrm: C.4.1 C.4
// expect: pass
// defparam still sets a parameter by hierarchical name.
module sub #(parameter int P = 1) (); endmodule
module m;
  sub u ();
  defparam u.P = 2;
endmodule
