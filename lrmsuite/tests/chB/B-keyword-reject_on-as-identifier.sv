// lrm: B
// expect: error
// kind: syntax
// "reject_on" is a reserved keyword and cannot name a variable (LRM Annex B, 5.6.2).
module m;
  int reject_on;
endmodule
