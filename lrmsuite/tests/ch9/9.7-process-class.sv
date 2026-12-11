// lrm: 9.7
// expect: pass
module m;
  process p;
  process::state s;
  initial begin
    p = process::self();
    s = p.status();
    p.kill();
    p.suspend();
    p.resume();
    p.await();
    p.srandom(1);
    void'(p.get_randstate());
    p.set_randstate("");
    if (s == process::FINISHED) $display("done");
  end
endmodule
