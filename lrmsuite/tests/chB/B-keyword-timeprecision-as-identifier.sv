// lrm: B
// expect: error
// kind: syntax
// "timeprecision" is a reserved keyword and cannot name a variable (LRM Annex B, 5.6.2).
module m;
  int timeprecision;
endmodule
