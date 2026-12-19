// lrm: 5.6.1 8.26.2
// expect: pass
// A class provides the method of an interface class, and implements a pure
// virtual method, whichever declaration is escaped.
interface class I;
  pure virtual function void \h ();
endclass
virtual class A;
  pure virtual function void g();
endclass
class C extends A implements \I ;
  virtual function void h(); endfunction
  virtual function void \g (); endfunction
endclass
module m;
  C c = new;
endmodule
