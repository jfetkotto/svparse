// lrm: B
// expect: error
// kind: syntax
// "always_comb" is a reserved keyword and cannot name a variable (LRM Annex B, 5.6.2).
module m;
  int always_comb;
endmodule
