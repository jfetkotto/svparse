// lrm: 20.14
// expect: error
// kind: semantic
module m;
  integer n;
  initial n = $dist_uniform(5, 1, 10);
endmodule
