// lrm: 8.26.6.3
// expect: pass
module m;
  interface class Base; pure virtual function void f(); endclass
  interface class L extends Base; endclass
  interface class R extends Base; endclass
  class C implements L, R;
    virtual function void f(); endfunction
  endclass
endmodule
