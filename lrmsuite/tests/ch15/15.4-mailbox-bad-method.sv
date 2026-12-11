// lrm: 15.4
// expect: error
// kind: semantic
module m;
  mailbox mb;
  initial mb.push(1);
endmodule
