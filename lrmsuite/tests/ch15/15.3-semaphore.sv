// lrm: 15.3
// expect: pass
module m;
  semaphore s;
  int n;
  initial begin
    s = new;
    s = new(2);
    s.put();
    s.put(2);
    s.get();
    s.get(2);
    n = s.try_get();
    n = s.try_get(2);
  end
endmodule
