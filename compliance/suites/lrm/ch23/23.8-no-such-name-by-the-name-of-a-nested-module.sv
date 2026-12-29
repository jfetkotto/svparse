// lrm: 23.8 23.6
// expect: error
// kind: semantic
// error-line: 10
// n is the module the reference is in, which has a y and no x.
module d;
  module n;
    int y;
    initial n.y = 1;
    initial n.x = 1;
  endmodule
  n u();
endmodule
