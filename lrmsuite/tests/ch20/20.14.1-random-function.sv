// lrm: 20.14.1
// expect: pass
module m;
  int seed = 1, r, u;
  initial begin
    r = $random;
    r = $random(seed);
    u = $urandom;
    u = $urandom_range(10, 1);
  end
endmodule
