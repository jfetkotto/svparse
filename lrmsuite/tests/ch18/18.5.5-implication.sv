// lrm: 18.5.5 18.5.6
// expect: pass
module m;
  class C;
    rand int a, b;
    rand bit s;
    constraint c1 { s -> a == 1; }
    constraint c2 { s -> { a == 1; b == 2; } }
    constraint c3 { if (s) a == 1; else a == 2; }
    constraint c4 { if (s) { a == 1; b == 1; } else { a == 2; } }
    constraint c5 { if (s) a == 1; else if (b) a == 3; else a == 4; }
    constraint c6 { (a > 0) -> b > 0; }
    constraint c7 { (a > 0) -> (b > 0) -> (s); }
  endclass
endmodule
