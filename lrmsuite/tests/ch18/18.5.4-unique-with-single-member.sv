// lrm: 18.5.4
// expect: pass
module m;
  class C; rand bit a; constraint u { unique {a}; } endclass
endmodule
