// lrm: 11.4.13
// expect: pass
module m;
  localparam bit R1 = 4'b1010 inside {4'b10?0};
  localparam bit R2 = 4'b1011 inside {4'b10?0};
  if (R1 !== 1 || R2 !== 0) $error("wildcard in set");
endmodule
