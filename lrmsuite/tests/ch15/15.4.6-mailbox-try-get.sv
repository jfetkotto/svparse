// lrm: 15.4.6 15.4
// expect: pass
// try_get returns 0 for an empty mailbox instead of blocking.
module m;
  mailbox #(int) mb;
  int v;
  initial begin
    mb = new(2);
    if (mb.try_get(v) != 0) $error("empty mailbox gave a message");
    mb.put(4);
    if (mb.try_get(v) <= 0 || v != 4) $error("try_get");
  end
endmodule
