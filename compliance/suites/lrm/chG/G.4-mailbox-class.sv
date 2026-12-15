// lrm: G.4
// expect: pass
// std::mailbox is parameterized by its message type.
module m;
  mailbox #(int) mb;
  mailbox mb2;
  int n;
  initial begin
    mb = new; mb.put(1); mb.get(n); n = mb.num();
  end
endmodule
