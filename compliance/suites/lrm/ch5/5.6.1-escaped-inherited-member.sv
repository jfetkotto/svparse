// lrm: 5.6.1 8.13
// expect: pass
// A member a base class declares escaped is found by its plain name in a
// subclass, and the reverse: "\bar " is the identifier bar.
class A;
  int \bar ;
  int baz;
  function int \f (); return 1; endfunction
endclass
class B extends A;
  function int g(); return bar + \baz + f() + \f (); endfunction
  function void h(); this.bar = 1; this.\bar = 2; super.\baz = 3; endfunction
endclass
module m;
  B b = new;
  int y;
  initial y = b.bar + b.\baz + b.g();
endmodule
