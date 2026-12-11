// lrm: 12.5.3
// expect: pass
// Overlapping items are a run time violation, not a compile time error.
module m;
  int s, r;
  initial unique case (s) 1: r = 1; 1: r = 2; endcase
endmodule
