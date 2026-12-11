// lrm: 11.12
// expect: error
// kind: semantic
module m;
  let f(x) = x + nosuch;
endmodule
