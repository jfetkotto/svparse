// lrm: 7.9.11
// expect: error
// kind: semantic
// A literal for an associative array gives index:value pairs.
module m;
  int a [string] = '{1, 2, 3};
endmodule
