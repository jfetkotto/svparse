// lrm: 7.10.2.2
// expect: error
// kind: semantic
module m;
  int q [$];
  initial q.insert(0);
endmodule
