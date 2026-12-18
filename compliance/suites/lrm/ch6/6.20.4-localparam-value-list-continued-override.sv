// lrm: 6.20.4 6.20.1
// expect: error
// kind: semantic
// error-line: 10
module child #(localparam int A = 1, B = 2) ();
  localparam int W = $bits(B);
  if (W != 32) $error("B is a local int");
endmodule
module m;
  child #(.B(5)) c ();
endmodule
