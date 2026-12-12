// lrm: 11.12
// expect: error
// kind: semantic
// error-line: 6
module m;
  let f(x) = x + nosuch;
endmodule
