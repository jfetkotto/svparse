// lrm: 5.6.1 15.4
// expect: pass
// The classes of the built-in package std are named with either spelling.
module m;
  \mailbox mb = new;
  \semaphore sm = new(1);
  std::\mailbox #(int) typed = new;
endmodule
