// lrm: 11.12
// expect: error
// kind: semantic
// error-line: 8
module m;
  let f(x, y) = x + y;
  int r;
  initial r = f(1);
endmodule
