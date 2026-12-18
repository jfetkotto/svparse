// lrm: 6.20.4
// expect: pass
module child #(localparam int A = 1, parameter int C = 3, D = 4) ();
  localparam int S = A + C + D;
  if (S != 15) $error("C and D are overridable");
endmodule
module m;
  child #(.C(5), .D(9)) c ();
endmodule
