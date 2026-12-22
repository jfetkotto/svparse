// lrm: 6.18 26.3
// expect: pass
// The forward typedef declares B in m and in the generate block from where it
// is written, so each A's member is the local B, which has j, not the B of the
// compilation unit.
class B;
  int k;
endclass
module m;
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
  A a = new;
  if (1) begin : g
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
    A a = new;
  end
endmodule
