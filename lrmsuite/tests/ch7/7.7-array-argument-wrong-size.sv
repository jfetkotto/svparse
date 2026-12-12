// lrm: 7.7
// expect: error
// kind: semantic
// error-line: 9
module m;
  function int sum(int a [4]); sum = a[0]; endfunction
  int x [5];
  int n;
  initial n = sum(x);
endmodule
