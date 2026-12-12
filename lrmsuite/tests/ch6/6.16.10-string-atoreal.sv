// lrm: 6.16.10 6.16
// expect: pass
// atoreal reads a real number and stops at the first character that does
// not fit.
module m;
  localparam string S = "Hello";
  localparam string R = "2.5e2xyz";
  if (R.atoreal() != 250.0) $error("atoreal");
endmodule
