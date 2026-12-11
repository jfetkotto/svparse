// lrm: B
// expect: error
// kind: syntax
// "pull1" is a reserved keyword and cannot name a variable (LRM Annex B, 5.6.2).
module m;
  int pull1;
endmodule
