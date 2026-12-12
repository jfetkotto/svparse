// lrm: 15.4
// expect: pass
module m;
  mailbox mb;
  mailbox #(int) ib;
  mailbox #(string) sb;
  int n, v;
  string s;
  initial begin
    mb = new; mb = new(4);
    ib = new;
    n = mb.num();
    mb.put(1);
    n = mb.try_put(2);
    mb.get(v);
    n = mb.try_get(v);
    mb.peek(v);
    n = mb.try_peek(v);
    ib.put(5);
    ib.get(v);
    sb.put("x");
    sb.get(s);
  end
endmodule
