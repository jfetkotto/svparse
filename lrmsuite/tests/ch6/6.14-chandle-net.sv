// lrm: 6.14
// expect: error
// kind: semantic
// A chandle is a variable and cannot be driven by a continuous assignment.
module m;
  chandle h;
  assign h = null;
endmodule
