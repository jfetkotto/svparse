// lrm: 15.4.2 15.4
// expect: pass
// num() is the number of messages held.
module m;
  mailbox #(int) mb;
  int v;
  initial begin
    mb = new(2);
    mb.put(1);
    mb.put(2);
    if (mb.num() != 2) $error("num");
  end
endmodule
