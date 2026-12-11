// lrm: B
// expect: error
// kind: syntax
// "sync_reject_on" is a reserved keyword and cannot name a variable (LRM Annex B, 5.6.2).
module m;
  int sync_reject_on;
endmodule
