// lrm: 15.4.3
// expect: error
// kind: semantic
module m;
  mailbox mb;
  initial mb.put();
endmodule
