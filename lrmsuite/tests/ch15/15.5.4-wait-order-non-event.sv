// lrm: 15.5.4
// expect: error
// kind: semantic
module m;
  event a; int x;
  initial wait_order (a, x);
endmodule
