// lrm: 6.18 26.3
// expect: pass
// The forward typedef declares B in q from where it is written, so A's member
// is q's B, which has j, not the B that p::* would supply.
package p;
  class B;
    int k;
  endclass
endpackage
package q;
  import p::*;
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
