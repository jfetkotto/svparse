// lrm: 26.2 6.18
// expect: pass
// q's forward typedef declares B in q from where it is written, so A's member
// is q's own B, and the package refers to nothing of the compilation unit.
class B;
  int k;
endclass
package q;
  typedef class B;
  class A;
    B b;
    function int f();
      return b.j;
    endfunction
  endclass
  class B;
    int j;
  endclass
endpackage
module top;
  q::A a = new;
  initial $display(a.f());
endmodule
