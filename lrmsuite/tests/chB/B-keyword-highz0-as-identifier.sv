// lrm: B
// expect: error
// kind: syntax
// "highz0" is a reserved keyword and cannot name a variable (LRM Annex B, 5.6.2).
module m;
  int highz0;
endmodule
