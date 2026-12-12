// lrm: 15.4.9
// expect: error
// kind: semantic
// error-line: 8
module m;
  mailbox #(int) ib;
  string s;
  initial ib.get(s);
endmodule
