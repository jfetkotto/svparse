// lrm: B
// expect: error
// kind: syntax
// "pulldown" is a reserved keyword and cannot name a variable (LRM Annex B, 5.6.2).
module m;
  int pulldown;
endmodule
