// lrm: 15.4.5 15.4
// expect: pass
// get removes the oldest message.
module m;
  mailbox #(int) mb;
  int v;
  initial begin
    mb = new(2);
    mb.put(1);
    mb.put(2);
    mb.get(v);
    if (v != 1 || mb.num() != 1) $error("get");
  end
endmodule
