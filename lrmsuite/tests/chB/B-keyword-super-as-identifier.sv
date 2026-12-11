// lrm: B
// expect: error
// kind: syntax
// "super" is a reserved keyword and cannot name a variable (LRM Annex B, 5.6.2).
module m;
  int super;
endmodule
