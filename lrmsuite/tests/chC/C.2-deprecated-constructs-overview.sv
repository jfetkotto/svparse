// lrm: C.2
// expect: pass
module sub #(parameter P = 1) (); endmodule
module m;
  sub u ();
  defparam u.P = 2;
endmodule
