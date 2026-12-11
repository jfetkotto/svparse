// lrm: 6.20.2 23.10.1
// expect: pass
module child #(parameter int P = 1) ();
  if (P != 9) $error("defparam");
endmodule
module m;
  child c ();
  defparam c.P = 9;
endmodule
