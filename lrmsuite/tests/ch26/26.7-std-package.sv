// lrm: 26.7
// expect: pass
module m;
  process p;
  semaphore s;
  mailbox mb;
  initial begin
    p = process::self();
    s = new;
    mb = new;
    void'(std::randomize(p));
  end
endmodule
