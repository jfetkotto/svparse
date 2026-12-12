// lrm: 8.26.2 8.26
// expect: pass
// A class extends at most one class but implements any number of interface
// classes, providing each of their methods.
interface class IPut; pure virtual function void put(int v); endclass
interface class IGet; pure virtual function int get(); endclass
class Base; int q [$]; endclass
class Fifo extends Base implements IPut, IGet;
  virtual function void put(int v); q.push_back(v); endfunction
  virtual function int get(); return q.pop_front(); endfunction
endclass
module m;
  Fifo f;
  IPut p;
  initial begin
    f = new;
    p = f;
    p.put(1);
    if (f.get() != 1) $error("put through the interface class");
  end
endmodule
