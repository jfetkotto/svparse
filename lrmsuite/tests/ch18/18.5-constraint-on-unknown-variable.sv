// lrm: 18.5
// expect: error
// kind: semantic
module m;
  class C; rand int a; constraint c { nosuch > 0; } endclass
endmodule
