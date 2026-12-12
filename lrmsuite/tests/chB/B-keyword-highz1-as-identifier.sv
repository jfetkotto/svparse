// lrm: B
// expect: error
// kind: syntax
// error-line: 7
// "highz1" is a reserved keyword and cannot name a variable (LRM Annex B, 5.6.2).
module m;
  int highz1;
endmodule
