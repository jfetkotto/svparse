// lrm: B
// expect: error
// kind: syntax
// error-line: 7
// "rtranif1" is a reserved keyword and cannot name a variable (LRM Annex B, 5.6.2).
module m;
  int rtranif1;
endmodule
