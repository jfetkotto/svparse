// lrm: 15.4.3
// expect: error
// kind: semantic
// error-line: 7
module m;
  mailbox mb;
  initial mb.put();
endmodule
