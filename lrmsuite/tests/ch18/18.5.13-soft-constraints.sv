// lrm: 18.5.13 18.5.13.1 18.5.13.2
// expect: pass
module m;
  class C;
    rand int a;
    rand bit [3:0] b;
    constraint c1 { soft a > 0; }
    constraint c2 { soft a inside {[1:10]}; }
    constraint c3 { soft b dist { 1 := 1, 2 := 2 }; }
    constraint c4 { if (a > 0) soft b == 1; }
    constraint c5 { disable soft a; }
    constraint c6 { disable soft b; }
  endclass
endmodule
