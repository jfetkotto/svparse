// lrm: 20.14.2
// expect: pass
module m;
  integer seed = 1, r;
  initial begin
    r = $dist_uniform(seed, 1, 10);
    r = $dist_normal(seed, 5, 2);
    r = $dist_exponential(seed, 4);
    r = $dist_poisson(seed, 3);
    r = $dist_chi_square(seed, 2);
    r = $dist_t(seed, 3);
    r = $dist_erlang(seed, 2, 3);
  end
endmodule
