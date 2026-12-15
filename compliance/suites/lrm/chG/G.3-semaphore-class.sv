// lrm: G.3
// expect: pass
// std::semaphore has new, put, get and try_get.
module m;
  semaphore s;
  int n;
  initial begin
    s = new(1); s.put(1); s.get(1); n = s.try_get(1);
  end
endmodule
