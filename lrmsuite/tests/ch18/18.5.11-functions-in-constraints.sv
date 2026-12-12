// lrm: 18.5.11
// expect: pass
module m;
  class C;
    rand int a, b;
    function int f(int x); return x * 2; endfunction
    function int g(); return 3; endfunction
    constraint c1 { a == f(b); }
    constraint c2 { a < g(); }
    constraint c3 { b == $countones(a); }
    constraint c4 { a inside {[f(1):f(2)]}; }
  endclass
endmodule
