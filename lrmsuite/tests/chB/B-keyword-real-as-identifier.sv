// lrm: B
// expect: error
// kind: syntax
// "real" is a reserved keyword and cannot name a variable (LRM Annex B, 5.6.2).
module m;
  int real;
endmodule
