// lrm: 18.5 18.5.1
// expect: pass
module m;
  class C;
    rand int a, b, c;
    rand bit [7:0] d;
    constraint c1 { a > 0; a < 10; }
    constraint c2 { b == a + 1; }
    constraint c3 { c inside {1, 2, [5:7]}; }
    constraint c4 { d != 0 && d != 255; }
    constraint c5;
    static constraint c6 { a != 5; }
    constraint c7 { a != b; b != c; }
    constraint c8 { !(a == 0); }
    constraint c9 { (a == 1) -> (b == 2); }
    constraint empty { }
  endclass
  constraint C::c5 { c > 100; }
endmodule
