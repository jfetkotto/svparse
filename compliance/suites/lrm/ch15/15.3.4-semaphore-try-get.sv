// lrm: 15.3.4 15.3
// expect: pass
// try_get(n) takes n keys and returns 1 if they are there, else returns 0
// without blocking.
module m;
  semaphore s;
  initial begin
    s = new(1);
    if (s.try_get(2) != 0) $error("took keys that were not there");
    if (s.try_get(1) != 1) $error("did not take the key");
  end
endmodule
