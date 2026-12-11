// lrm: 18.5.8
// expect: pass
module m;
  class Inner; rand int x; endclass
  class Outer;
    rand Inner i;
    rand int y;
    constraint c { i.x < y; }
  endclass
endmodule
