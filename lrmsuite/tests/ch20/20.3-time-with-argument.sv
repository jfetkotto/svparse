// lrm: 20.3
// expect: error
// kind: semantic
// error-line: 7
module m;
  time t;
  initial t = $time(1);
endmodule
