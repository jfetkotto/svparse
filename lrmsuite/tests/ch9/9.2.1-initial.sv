// lrm: 9.2.1
// expect: pass
module m;
  int x;
  initial x = 1;
  initial begin x = 2; end
  initial #5 x = 3;
endmodule
