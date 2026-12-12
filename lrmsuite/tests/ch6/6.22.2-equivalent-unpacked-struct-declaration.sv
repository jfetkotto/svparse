// lrm: 6.22.2
// expect: pass
module m;
  struct {int A; int B;} AB1, AB2;
  initial AB1 = AB2;
endmodule
