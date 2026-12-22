// lrm: 8.13 8.23
// expect: pass
// A base class nested in another class, named through a typedef of the outer
// class and through a typedef of the nested one; its members are inherited.
class Outer;
  class Inner;
    int v;
  endclass
endclass
typedef Outer T;
typedef Outer::Inner TI;
class D1 extends T::Inner;
  function void f(); v = 1; endfunction
endclass
class D2 extends TI;
  function void f(); v = 2; endfunction
endclass
module m;
  D1 a;
  D2 b;
  initial begin
    a = new;
    b = new;
    a.f();
    b.f();
  end
endmodule
