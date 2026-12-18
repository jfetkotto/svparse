// lrm: 6.20.4
// expect: error
// kind: semantic
// error-line: 10
module child #(localparam int A = 1, int C = 3) ();
  localparam int W = $bits(C);
  if (W != 32) $error("C is a local int");
endmodule
module m;
  child #(.C(5)) c ();
endmodule
