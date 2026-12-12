// lrm: 7.12.2
// expect: error
// kind: semantic
// error-line: 8
// reverse and shuffle take no with clause.
module m;
  int a [] = '{3, 1, 2};
  initial a.reverse with (item);
endmodule
