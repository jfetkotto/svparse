// lrm: 14.11
// expect: error
// kind: semantic
// ## in a procedural block needs a default clocking.
module m;
  initial ##1;
endmodule
