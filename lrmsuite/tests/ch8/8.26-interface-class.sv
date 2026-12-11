// lrm: 8.26 8.26.1 8.26.2
// expect: pass
module m;
  interface class IPut;
    pure virtual function void put(int v);
  endclass
  interface class IGet;
    pure virtual function int get();
  endclass
  interface class IBoth extends IPut, IGet;
  endclass
  class Fifo implements IBoth;
    int q [$];
    virtual function void put(int v); q.push_back(v); endfunction
    virtual function int get(); return q.pop_front(); endfunction
  endclass
  IPut p; Fifo f;
  initial begin f = new; p = f; p.put(1); end
endmodule
