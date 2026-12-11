// lrm: 7.10.2.7
// expect: error
// kind: semantic
module m;
  string q [$];
  struct { int a; } s;
  initial q.push_back(s);
endmodule
