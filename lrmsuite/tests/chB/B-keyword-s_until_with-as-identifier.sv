// lrm: B
// expect: error
// kind: syntax
// "s_until_with" is a reserved keyword and cannot name a variable (LRM Annex B, 5.6.2).
module m;
  int s_until_with;
endmodule
