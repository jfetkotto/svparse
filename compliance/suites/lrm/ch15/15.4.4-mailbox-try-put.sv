// lrm: 15.4.4 15.4
// expect: pass
// try_put stores a message if the bounded mailbox has room, returning 1, and
// returns 0 when it is full.
module m;
  mailbox #(int) mb;
  int v;
  initial begin
    mb = new(2);
    if (mb.try_put(1) != 1 || mb.try_put(2) != 1) $error("room expected");
    if (mb.try_put(3) != 0) $error("full mailbox took a message");
  end
endmodule
