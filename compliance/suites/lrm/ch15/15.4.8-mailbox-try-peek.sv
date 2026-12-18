// lrm: 15.4.8 15.4
// expect: pass
// try_peek returns 0 for an empty mailbox and copies without removing
// otherwise.
module m;
  mailbox #(int) mb;
  int v;
  initial begin
    mb = new(2);
    if (mb.try_peek(v) != 0) $error("empty mailbox");
    mb.put(6);
    if (mb.try_peek(v) <= 0 || v != 6 || mb.num() != 1) $error("try_peek");
  end
endmodule
