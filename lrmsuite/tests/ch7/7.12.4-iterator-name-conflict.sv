// lrm: 7.12.4
// expect: error
// kind: semantic
module m;
  int a [] = '{1, 2};
  int x;
  int q [$];
  initial q = a.find(x) with (x == y);
endmodule
