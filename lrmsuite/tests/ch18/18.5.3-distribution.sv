// lrm: 18.5.3
// expect: pass
module m;
  class C;
    rand int a;
    rand bit [3:0] b;
    int w = 2;
    constraint c1 { a dist { 1 := 1, 2 := 2, [3:5] := 3 }; }
    constraint c2 { a dist { 1 :/ 1, [2:4] :/ 3 }; }
    constraint c3 { b dist { 0 := 10, [1:15] :/ 90, default :/ 1 }; }
    constraint c4 { a dist { 1 := w, 2 := w + 1 }; }
  endclass
endmodule
