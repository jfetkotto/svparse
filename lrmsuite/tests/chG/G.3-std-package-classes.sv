// lrm: G.1 G.2 G.3 G.4 G.5 G.6 G.7
// expect: pass
module m;
  semaphore s;
  mailbox #(int) mb;
  mailbox mb2;
  process p;
  weak_reference #(process) w;
  int n;
  initial begin
    s = new(1); s.put(1); s.get(1); n = s.try_get(1);
    mb = new; mb.put(1); mb.get(n); n = mb.num();
    p = process::self(); p.status(); p.kill();
    n = std::randomize(n);
  end
endmodule
