// lrm: 15.4.1
// expect: pass
// A negative bound is treated as unbounded at run time; it is not a compile error.
module m;
  mailbox mb;
  initial mb = new(-1);
endmodule
