// lrm: B
// expect: error
// kind: syntax
// error-line: 7
// "sync_accept_on" is a reserved keyword and cannot name a variable (LRM Annex B, 5.6.2).
module m;
  int sync_accept_on;
endmodule
