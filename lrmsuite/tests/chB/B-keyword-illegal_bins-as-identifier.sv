// lrm: B
// expect: error
// kind: syntax
// "illegal_bins" is a reserved keyword and cannot name a variable (LRM Annex B, 5.6.2).
module m;
  int illegal_bins;
endmodule
