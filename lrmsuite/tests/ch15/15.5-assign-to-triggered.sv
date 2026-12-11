// lrm: 15.5.3
// expect: error
// kind: semantic
module m;
  event e;
  initial e.triggered = 1;
endmodule
