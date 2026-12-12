// lrm: 8.26.8
// expect: pass
interface class ic;
  pure virtual function int f(int x = 3);
endclass
class c implements ic;
  virtual function int f(int x = 3); return x; endfunction
endclass
