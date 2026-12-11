// lrm: 18.5.2
// expect: pass
module m;
  class A; rand int a; constraint c { a > 0; } endclass
  class B extends A; constraint c { a > 10; } endclass
  class C extends A; rand int b; constraint d { b < a; } endclass
endmodule
