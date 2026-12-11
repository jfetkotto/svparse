// lrm: 15.5.4
// expect: pass
module m;
  event a;
  initial wait_order (a);
endmodule
