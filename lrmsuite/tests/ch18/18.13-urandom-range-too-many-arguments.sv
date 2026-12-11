// lrm: 18.13.2
// expect: error
// kind: semantic
module m;
  int n;
  initial n = $urandom_range(1, 2, 3);
endmodule
