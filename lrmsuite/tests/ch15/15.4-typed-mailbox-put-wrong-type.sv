// lrm: 15.4.9
// expect: error
// kind: semantic
// error-line: 8
module m;
  mailbox #(int) ib;
  struct { int a; } st;
  initial ib.put(st);
endmodule
