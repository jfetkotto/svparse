// lrm: 6.21 3.2
// expect: pass
// A module may declare its default lifetime.
module automatic m;
  int x;
endmodule
module static n;
  int y;
endmodule
