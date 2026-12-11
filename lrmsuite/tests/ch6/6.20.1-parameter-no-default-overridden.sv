// lrm: 6.20.1 6.20.2
// expect: pass
// A parameter without a default must be given a value by every instance.
module child #(parameter int P) ();
  if (P != 7) $error("P");
endmodule
module m;
  child #(.P(7)) c ();
endmodule
