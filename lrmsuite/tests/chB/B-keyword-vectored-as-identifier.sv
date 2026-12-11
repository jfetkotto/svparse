// lrm: B
// expect: error
// kind: syntax
// "vectored" is a reserved keyword and cannot name a variable (LRM Annex B, 5.6.2).
module m;
  int vectored;
endmodule
