// lrm: 20.14
// expect: pass
module m;
  integer seed, n;
  initial begin
    n = $random;
    n = $random(seed);
    n = $dist_uniform(seed, 1, 10);
    n = $dist_normal(seed, 5, 2);
    n = $dist_exponential(seed, 5);
    n = $dist_poisson(seed, 5);
    n = $dist_chi_square(seed, 5);
    n = $dist_t(seed, 5);
    n = $dist_erlang(seed, 5, 3);
  end
endmodule
