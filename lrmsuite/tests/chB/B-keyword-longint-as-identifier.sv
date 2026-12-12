// lrm: B
// expect: error
// kind: syntax
// error-line: 7
// "longint" is a reserved keyword and cannot name a variable (LRM Annex B, 5.6.2).
module m;
  int longint;
endmodule
