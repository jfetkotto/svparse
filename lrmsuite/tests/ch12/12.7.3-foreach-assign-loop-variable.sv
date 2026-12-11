// lrm: 12.7.3
// expect: error
// kind: semantic
// The loop variable is read only.
module m;
  int a [4];
  initial foreach (a[i]) i = 0;
endmodule
