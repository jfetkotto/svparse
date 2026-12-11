// lrm: B
// expect: error
// kind: syntax
// "for" is a reserved keyword and cannot name a variable (LRM Annex B, 5.6.2).
module m;
  int for;
endmodule
