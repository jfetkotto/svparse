// lrm: A.2.12
// expect: pass
module m;
  let a = 1;
  let b() = 2;
  let c(x) = x;
  let d(x, y = 1) = x + y;
  let e(logic [3:0] x, int y) = x + y;
  let f(untyped x) = x;
endmodule
