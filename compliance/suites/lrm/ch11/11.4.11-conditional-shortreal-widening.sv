// lrm: 11.4.11 11.8.1
// expect: pass
module m;
  localparam shortreal S = 1.0;
  localparam real R = 1 ? 16777217 : S;
  if (R != 16777216.0) $error("missing rounding before widening");
endmodule
