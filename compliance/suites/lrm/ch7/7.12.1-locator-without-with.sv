// lrm: 7.12.1
// expect: error
// kind: semantic
// error-line: 9
// find and its relatives need a with clause.
module m;
  int a [] = '{1, 2, 3};
  int q [$];
  initial q = a.find();
endmodule
