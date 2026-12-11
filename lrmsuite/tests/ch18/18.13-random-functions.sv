// lrm: 18.13 18.13.1 18.13.2 18.13.3 18.13.4 18.13.5
// expect: pass
module m;
  class C; endclass
  C c;
  int n, s;
  string st;
  initial begin
    n = $urandom;
    n = $urandom();
    n = $urandom(3);
    n = $urandom_range(10);
    n = $urandom_range(10, 0);
    n = $urandom_range(0, 10);
    $urandom_range(5);
    c = new;
    c.srandom(1);
    st = c.get_randstate();
    c.set_randstate(st);
    n = $random;
    n = $random(s);
    n = $dist_uniform(s, 0, 10);
    n = $dist_normal(s, 0, 10);
    n = $dist_exponential(s, 10);
    n = $dist_poisson(s, 5);
    n = $dist_chi_square(s, 5);
    n = $dist_t(s, 5);
    n = $dist_erlang(s, 5, 5);
  end
endmodule
