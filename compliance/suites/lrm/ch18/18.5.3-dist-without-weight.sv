// lrm: 18.5.3
// expect: pass
// A dist item without a weight defaults to := 1.
module m;
  class C; rand int a; constraint c { a dist { 1, 2, [3:5] }; } endclass
endmodule
