// lrm: 15.5.3
// expect: error
// kind: semantic
// error-line: 7
module m;
  event e;
  initial e.triggered = 1;
endmodule
