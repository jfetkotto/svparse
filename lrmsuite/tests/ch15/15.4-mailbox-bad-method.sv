// lrm: 15.4
// expect: error
// kind: semantic
// error-line: 7
module m;
  mailbox mb;
  initial mb.push(1);
endmodule
