// lrm: 7.10.5
// expect: error
// kind: semantic
module m;
  int n = 3;
  int q [$:n];
endmodule
