// lrm: 8.26.6
// expect: error
// kind: semantic
// error-line: 11 12
interface class a;
  pure virtual function void f();
endclass
interface class b;
  pure virtual function int f();
endclass
class c implements a, b;
  virtual function void f(); endfunction
endclass
