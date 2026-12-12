// lrm: 6.20.2 23.10
// expect: pass
// Parameters are overridden by name or by position; each instance checks
// its own values.
module child #(parameter int A = 1, B = 2, EXPECT = 3) ();
  if (A + B != EXPECT) $error("A + B is %0d, expected %0d", A + B, EXPECT);
endmodule
module m;
  child #(.A(10), .EXPECT(12)) c1 ();
  child #(10, 20, 30) c2 ();
  child #(.B(5), .A(4), .EXPECT(9)) c3 ();
  child #(.A(3), .EXPECT(5)) c4 ();
endmodule
