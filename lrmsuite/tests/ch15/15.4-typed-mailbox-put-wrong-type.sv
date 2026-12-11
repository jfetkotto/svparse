// lrm: 15.4.9
// expect: error
// kind: semantic
module m;
  mailbox #(int) ib;
  struct { int a; } st;
  initial ib.put(st);
endmodule
