// lrm: 15.3.2 15.3
// expect: pass
// put(n) returns n keys, by default one.
module m;
  semaphore s;
  initial begin
    s = new;
    s.put();
    s.put(2);
    if (s.try_get(3) != 1) $error("put did not add keys");
  end
endmodule
