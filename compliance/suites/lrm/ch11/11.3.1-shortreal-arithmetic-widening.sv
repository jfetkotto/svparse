// lrm: 11.3.1 11.8.1
// expect: pass
module m;
  localparam shortreal S = 1.0;
  localparam real R = S + 16777217;
  if (R != 16777216.0) $error("missing rounding before widening");
endmodule
