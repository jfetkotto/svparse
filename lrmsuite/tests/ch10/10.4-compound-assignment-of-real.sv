// lrm: 10.4 11.4.1
// expect: pass
module m;
  real r;
  initial begin r += 1.5; r -= 1; r *= 2; r /= 4; end
endmodule
