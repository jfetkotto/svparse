// lrm: 18.5.1
// expect: pass
module m;
  class C;
    rand int a;
    extern constraint c;
    constraint d;
  endclass
  constraint C::c { a > 0; }
  constraint C::d { a < 5; }
endmodule
