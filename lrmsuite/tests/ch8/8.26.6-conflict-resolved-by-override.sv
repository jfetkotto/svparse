// lrm: 8.26.6
// expect: pass
interface class a;
  pure virtual function void f(int x);
endclass
interface class b;
  pure virtual function void f(int x);
endclass
class c implements a, b;
  virtual function void f(int x); endfunction
endclass
