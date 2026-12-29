// lrm: 25.3 23.4 23.6
// expect: error
// kind: semantic
// error-line: 11
// An interface that nothing instantiates has no implicit instance.
module top;
  interface bus;
    int x;
  endinterface
  // No instance is called bus.
  initial bus.x = 1;
endmodule
