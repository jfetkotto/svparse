// lrm: B
// expect: error
// kind: syntax
// "priority" is a reserved keyword and cannot name a variable (LRM Annex B, 5.6.2).
module m;
  int priority;
endmodule
