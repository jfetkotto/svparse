// lrm: 15.4.7 15.4
// expect: pass
// peek copies the oldest message without removing it.
module m;
  mailbox #(int) mb;
  int v;
  initial begin
    mb = new(2);
    mb.put(5);
    mb.peek(v);
    if (v != 5 || mb.num() != 1) $error("peek");
  end
endmodule
