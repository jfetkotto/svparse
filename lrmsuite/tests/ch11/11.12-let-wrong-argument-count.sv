// lrm: 11.12
// expect: error
// kind: semantic
module m;
  let f(x, y) = x + y;
  int r;
  initial r = f(1);
endmodule
