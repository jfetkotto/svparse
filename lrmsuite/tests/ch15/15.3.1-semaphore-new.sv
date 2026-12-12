// lrm: 15.3.1 15.3
// expect: pass
// new(n) creates a semaphore holding n keys; with no argument it holds none.
module m;
  semaphore s;
  initial begin
    s = new(2);
    if (s.try_get(2) != 1) $error("two keys expected");
    s = new;
    if (s.try_get() != 0) $error("no keys expected");
  end
endmodule
