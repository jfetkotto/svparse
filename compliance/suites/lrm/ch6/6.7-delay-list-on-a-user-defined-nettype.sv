// lrm: 6.7
// expect: error
// kind: semantic
// error-line: 9
// delay_control is one delay, a single value or a min:typ:max, not a list of
// rise, fall and turn-off delays.
module m;
  nettype real rnet;
  rnet #(1, 2) a;
endmodule
