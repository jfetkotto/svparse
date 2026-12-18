// lrm: 6.20.4 6.20.3
// expect: error
// kind: semantic
// error-line: 11
module child #(localparam int A = 1, type T = int) ();
  T x;
  localparam int W = $bits(x);
  if (W != 32) $error("T is a local type");
endmodule
module m;
  child #(.T(byte)) c ();
endmodule
