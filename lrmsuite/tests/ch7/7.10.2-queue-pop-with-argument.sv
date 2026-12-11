// lrm: 7.10.2.4
// expect: error
// kind: semantic
module m;
  int q [$];
  int n;
  initial n = q.pop_front(1);
endmodule
