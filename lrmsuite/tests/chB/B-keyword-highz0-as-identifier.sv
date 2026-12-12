// lrm: B
// expect: error
// kind: syntax
// error-line: 7
// "highz0" is a reserved keyword and cannot name a variable (LRM Annex B, 5.6.2).
module m;
  int highz0;
endmodule
