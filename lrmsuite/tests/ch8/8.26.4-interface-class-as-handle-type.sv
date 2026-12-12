// lrm: 8.26.4
// expect: pass
interface class ic;
  pure virtual function void f();
endclass
class c implements ic;
  virtual function void f(); endfunction
endclass
module m;
  ic h;
  c o = new;
  initial h = o;
endmodule
