// lrm: 18.5.7.1
// expect: error
// kind: semantic
// error-line: 6
module m;
  class C; rand int a [4]; constraint c { foreach (a[i, j]) a[i] > 0; } endclass
endmodule
