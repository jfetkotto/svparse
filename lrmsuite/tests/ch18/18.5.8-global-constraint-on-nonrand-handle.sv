// lrm: 18.5.8
// expect: pass
// A non-rand handle is not randomized, so its members act as state values.
module m;
  class Inner; rand int x; endclass
  class Outer; Inner i; rand int y; constraint c { i.x < y; } endclass
endmodule
