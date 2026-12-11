// lrm: 20.3
// expect: error
// kind: semantic
module m;
  time t;
  initial t = $time(1);
endmodule
