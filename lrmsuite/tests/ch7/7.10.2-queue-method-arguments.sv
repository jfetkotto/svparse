// lrm: 7.10.2.2
// expect: error
// kind: semantic
// error-line: 7
module m;
  int q [$];
  initial q.insert(0);
endmodule
